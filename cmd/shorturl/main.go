package main

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"os/signal"
	"shorturl/internal/app"
	"shorturl/web"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func fatal(msg string) { slog.Error(msg); os.Exit(1) }
func number(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 100000 {
			fatal("Valor inválido em / Invalid value for " + key)
		}
		return n
	}
	return fallback
}
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		c := http.Client{Timeout: 3 * time.Second}
		r, err := c.Get("http://127.0.0.1:9090/health/ready")
		if err != nil || r.StatusCode != 200 {
			fatal("Indisponível / Unavailable")
		}
		r.Body.Close()
		return
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		fatal("DATABASE_URL ausente / Missing DATABASE_URL")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		fatal("DATABASE_URL inválida / Invalid DATABASE_URL")
	}
	cfg.MaxConns = int32(number("DB_MAX_CONNECTIONS", 10))
	cfg.ConnConfig.Tracer = app.Tracer{}
	cfg.ConnConfig.RuntimeParams["timezone"] = "UTC"
	p, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		fatal("Conexão inválida / Invalid connection")
	}
	defer p.Close()
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "migrate":
			if app.Migrate(p) != nil {
				fatal("Falha na migração / Migration failed")
			}
			return
		case "revoke":
			if len(os.Args) != 3 || app.Revoke(ctx, p, os.Args[2]) != nil {
				fatal("Falha ao invalidar o código / Could not revoke code")
			}
			return
		case "block":
			if len(os.Args) != 3 || app.Block(ctx, p, os.Args[2]) != nil {
				fatal("Falha ao bloquear a conta / Could not block the account")
			}
			return
		case "serve":
		default:
			fatal("Use serve, migrate, revoke CODIGO, block CODIGO ou healthcheck / Use serve, migrate, revoke CODE, block CODE or healthcheck")
		}
	}
	base := strings.TrimRight(os.Getenv("PUBLIC_BASE_URL"), "/")
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && u.Scheme != "http") {
		fatal("PUBLIC_BASE_URL inválida / Invalid PUBLIC_BASE_URL")
	}
	assets, err := fs.Sub(web.Assets, "dist")
	if err != nil {
		fatal("Frontend ausente / Missing frontend")
	}
	service := app.New(p, base, [3]int{number("RATE_LIMIT_CREATE", 10), number("RATE_LIMIT_MANAGE", 30), number("RATE_LIMIT_REDIRECT", 120)}, app.Site(assets))
	service.IniciarChecagem(ctx, os.Getenv("SAFE_BROWSING_API_KEY"))
	if issuer := os.Getenv("OIDC_ISSUER"); issuer != "" {
		id := os.Getenv("OIDC_CLIENT_ID")
		if id == "" {
			fatal("OIDC_CLIENT_ID ausente / Missing OIDC_CLIENT_ID")
		}
		service.Auth = &app.Auth{Issuer: issuer, ClientID: id, ClientSecret: os.Getenv("OIDC_CLIENT_SECRET"), OrgID: os.Getenv("OIDC_ORG_ID")}
	}
	if host := os.Getenv("TRUSTED_PROXY"); host != "" {
		addrs, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
		if err != nil {
			fatal("Proxy desconhecido / Unknown proxy")
		}
		for _, ip := range addrs {
			service.Trusted = append(service.Trusted, netip.Addr(ip).Unmap())
		}
	}
	go func() {
		timer := time.NewTicker(15 * time.Minute)
		defer timer.Stop()
		for {
			select {
			case <-timer.C:
				if _, err := p.Exec(ctx, "DELETE FROM rate_limits WHERE bucket < now()-interval '1 hour'"); err != nil {
					slog.Warn("Falha na limpeza das cotas / Rate limit cleanup failed")
				}
				if _, err := p.Exec(ctx, "DELETE FROM sessions WHERE expires_at < now()"); err != nil {
					slog.Warn("Falha na limpeza das sessões / Session cleanup failed")
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	servers := []*http.Server{{Addr: ":8080", Handler: service}, {Addr: ":9090", Handler: service.Monitor}}
	for _, srv := range servers {
		srv.ReadHeaderTimeout = 5 * time.Second
		srv.ReadTimeout = 10 * time.Second
		srv.WriteTimeout = 15 * time.Second
		srv.IdleTimeout = time.Minute
		go func() {
			if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
				fatal("Falha no servidor / Server failed at " + srv.Addr)
			}
		}()
	}
	slog.Info("ShortURL disponível / ShortURL ready")
	<-ctx.Done()
	end, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, srv := range servers {
		if srv.Shutdown(end) != nil {
			slog.Warn("Prazo de encerramento excedido / Shutdown timed out")
		}
	}
}
