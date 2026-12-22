package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/net/idna"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type App struct {
	consulta *consultaDestino
	Base     string
	db       *pgxpool.Pool
	limits   [3]int
	Trusted  []netip.Addr
	Auth     *Auth
	Monitor  http.Handler
	mux      *http.ServeMux
	metrics  *metrics
}
type Link struct {
	Code    string     `json:"code"`
	URL     string     `json:"url"`
	Short   string     `json:"short_url"`
	Created time.Time  `json:"created_at"`
	Expires time.Time  `json:"expires_at"`
	Last    *time.Time `json:"last_accessed_at"`
	Count   int64      `json:"click_count"`
	Status  string     `json:"status"`
}

// Converte acentos e caracteres equivalentes para a forma usada pelo DNS.
// Converts accents and lookalike characters to the form used by DNS.
var hostProfile = idna.New(idna.MapForLookup(), idna.BidiRule(), idna.StrictDomainName(true), idna.Transitional(false), idna.CheckHyphens(false))

const label = `[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?`

var domain = regexp.MustCompile(`^(` + label + `\.)+([a-z]{2,63}|xn--[a-z0-9-]{0,58}[a-z0-9])$`)

// asciiHost devolve vazio quando o domínio não é válido.
// asciiHost returns an empty string for an invalid domain.
func asciiHost(host string) string {
	if _, err := netip.ParseAddr(host); err == nil {
		return host
	}
	ascii, err := hostProfile.ToASCII(host)
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(ascii, ".")
}

func valid(raw, own string) bool {
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 4096 || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") || strings.ContainsAny(raw, " \\") {
		return false
	}
	if p := u.Port(); p != "" {
		if n, err := strconv.ParseUint(p, 10, 16); err != nil || n == 0 {
			return false
		}
	}
	// As regras valem para o endereço convertido, que é o que o navegador abre.
	// Rules apply to the converted host, which is what browsers open.
	host := asciiHost(u.Hostname())
	if strings.EqualFold(host, asciiHost(own)) || strings.HasSuffix(host, ".localhost") || strings.Contains(host, "%") {
		return false
	}
	if ip, e := netip.ParseAddr(host); e == nil {
		ip = ip.Unmap()
		if !ip.IsGlobalUnicast() || ip.IsPrivate() {
			return false
		}
		for _, block := range []string{"100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4", "2001:db8::/32"} {
			if netip.MustParsePrefix(block).Contains(ip) {
				return false
			}
		}
		return true
	}
	return len(host) <= 253 && domain.MatchString(host)
}

// location prepara o destino para o cabeçalho Location, que só aceita ASCII.
// O restante do endereço permanece como foi digitado.
// location prepares the target for the ASCII-only Location header.
// The rest of the address stays as typed.
func location(raw string) string {
	ascii := func(s string) bool { return strings.IndexFunc(s, func(r rune) bool { return r > 127 }) < 0 }
	if ascii(raw) {
		return raw
	}
	u, err := url.Parse(raw)
	scheme, rest, _ := strings.Cut(raw, "://")
	if err == nil && !ascii(u.Hostname()) {
		path := ""
		if i := strings.IndexAny(rest, "/?#"); i >= 0 {
			path = rest[i:]
		}
		rest = asciiHost(u.Hostname())
		if p := u.Port(); p != "" {
			rest += ":" + p
		}
		rest += path
	}
	var b strings.Builder
	b.WriteString(scheme + "://")
	for i := range len(rest) {
		if rest[i] > 127 {
			fmt.Fprintf(&b, "%%%02X", rest[i])
		} else {
			b.WriteByte(rest[i])
		}
	}
	return b.String()
}

const statusColumn = `CASE WHEN revoked_at IS NOT NULL THEN 'revoked' WHEN expires_at<=now() THEN 'expired' ELSE 'active' END`

var codeRE = regexp.MustCompile("^[a-zA-Z0-9]{8}$")

func random(n int) string {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		var x [1]byte
		for {
			rand.Read(x[:])
			if x[0] < 248 {
				b[i] = alphabet[int(x[0])%62]
				break
			}
		}
	}
	return string(b)
}
func New(db *pgxpool.Pool, base string, limits [3]int, site http.Handler) *App {
	a := &App{Base: base, db: db, limits: limits, mux: http.NewServeMux()}
	a.setup()
	a.mux.HandleFunc("POST /api/v1/urls", a.wrap("create", 0, a.private("create", 0, a.create)))
	a.mux.HandleFunc("GET /api/v1/urls", a.wrap("manage", 1, a.private("manage", 1, a.list)))
	a.mux.HandleFunc("DELETE /api/v1/urls", a.wrap("manage", 1, a.private("manage", 1, a.deleteLinks)))
	for _, m := range []string{"GET", "DELETE"} {
		a.mux.HandleFunc(m+" /api/v1/urls/{code}", a.wrap("manage", 1, a.private("manage", 1, a.manage)))
	}
	redirect := a.wrap("redirect", 2, a.redirect)
	a.mux.HandleFunc("GET /{code}", func(w http.ResponseWriter, r *http.Request) {
		// /favicon.ico e similares não usam banco nem cota.
		// Paths that cannot be codes, such as /favicon.ico, skip database and quota.
		if !codeRE.MatchString(r.PathValue("code")) {
			a.metrics.observe("redirect", http.StatusNotFound, time.Now())
			writeError(w, r, http.StatusNotFound)
			return
		}
		redirect(w, r)
	})
	a.authRoutes()
	if site != nil {
		a.mux.Handle("GET /", site)
		// Rotas exatas têm precedência sobre /{code}.
		for _, path := range pagePaths {
			a.mux.Handle("GET "+path, site)
		}
	}
	return a
}
func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
	w.Header().Set("Cache-Control", "no-store")
	a.mux.ServeHTTP(w, r)
}
func (a *App) client(r *http.Request) string {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip, _ := netip.ParseAddr(host)
	for _, trusted := range a.Trusted {
		if ip == trusted {
			parts := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
			if real, e := netip.ParseAddr(strings.TrimSpace(parts[len(parts)-1])); e == nil {
				return real.String()
			}
		}
	}
	return host
}

// Um cliente IPv6 costuma controlar um /64 inteiro. A cota vale para a rede.
// IPv6 clients usually control a whole /64, so the quota covers the network.
func quotaKey(client string) string {
	ip, err := netip.ParseAddr(client)
	if err != nil {
		return client
	}
	ip = ip.Unmap()
	if ip.Is4() {
		return ip.String()
	}
	network, _ := ip.Prefix(64)
	return network.String()
}

// Convenção do nginx para conexão encerrada pelo cliente.
// Nginx convention for a connection closed by the client.
const statusClientGone = 499

// hit conta um pedido na janela do minuto atual.
// hit counts one request in the current minute window.
func (a *App) hit(ctx context.Context, id string) (n int, err error) {
	key := sha256.Sum256([]byte(id))
	err = a.db.QueryRow(ctx, `INSERT INTO rate_limits VALUES($1,date_trunc('minute',now()),1)
 ON CONFLICT (id) DO UPDATE SET hits=CASE WHEN rate_limits.bucket=excluded.bucket THEN rate_limits.hits+1 ELSE 1 END,bucket=excluded.bucket RETURNING hits`, key[:]).Scan(&n)
	return n, err
}

type endpoint func(http.ResponseWriter, *http.Request) (int, error)

func (a *App) wrap(route string, i int, fn endpoint) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		n, err := a.hit(ctx, route+quotaKey(a.client(r)))
		status := 503
		if err == nil {
			if n > a.limits[i] {
				status = 429
				a.metrics.blocked.Inc()
			} else {
				status, err = fn(w, r.WithContext(ctx))
			}
		}
		// O visitante desistiu: não há quem receba a resposta nem falha de banco.
		// The client left, so nobody gets the response and the database is fine.
		if errors.Is(err, context.Canceled) && r.Context().Err() != nil {
			a.metrics.observe(route, statusClientGone, start)
			w.WriteHeader(statusClientGone)
			return
		}
		if err != nil {
			status = 503
			a.metrics.errors.Inc()
			slog.Warn("Falha de banco / Database error", "route", route)
		}
		a.metrics.observe(route, status, start)
		if status >= 400 {
			writeError(w, r, status)
		}
	}
}
func respond(w http.ResponseWriter, status int, v Link) (int, error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
	return status, nil
}
func (a *App) create(w http.ResponseWriter, r *http.Request) (int, error) {
	var in struct {
		URL     string     `json:"url"`
		Expires *time.Time `json:"expires_at"`
	}
	base, _ := url.Parse(a.Base)
	raw, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 16384))
	if e != nil || json.Unmarshal(raw, &in) != nil || !valid(in.URL, base.Hostname()) {
		return 400, nil
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	max := now.AddDate(2, 0, 0)
	if now.Month() != max.Month() {
		max = max.AddDate(0, 0, -1)
	}
	l := Link{URL: in.URL, Created: now, Expires: max, Status: "active"}
	if in.Expires != nil {
		l.Expires = in.Expires.UTC().Truncate(time.Microsecond)
		if !l.Expires.After(now) || l.Expires.After(max) {
			return 400, nil
		}
	}
	if a.consulta != nil {
		listados, err := a.consulta.verificar(r.Context(), []string{l.URL})
		if err != nil {
			return 503, nil
		}
		if listados[l.URL] {
			return 403, nil
		}
	}
	// A coluna da antiga chave de gestão continua obrigatória para a versão
	// anterior funcionar no rollback; recebe um valor que ninguém conhece.
	hash := sha256.Sum256([]byte(random(44)))
	ctx := r.Context()
	tx, err := a.transacaoConta(r, ctx.Value(subjectKey{}).(string))
	if errors.Is(err, pgx.ErrNoRows) {
		return 401, nil
	}
	if err != nil {
		return 503, err
	}
	defer tx.Rollback(ctx)
	for {
		l.Code = random(8)
		res, e := tx.Exec(ctx, `INSERT INTO urls(code,original_url,management_token_hash,created_at,expires_at,owner_subject) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT DO NOTHING`, l.Code, l.URL, hash[:], now, l.Expires, r.Context().Value(subjectKey{}))
		if e != nil {
			return 503, e
		}
		if res.RowsAffected() > 0 {
			break
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 503, err
	}
	l.Short = a.Base + "/" + l.Code
	a.metrics.created.Inc()
	return respond(w, 201, l)
}
func (a *App) manage(w http.ResponseWriter, r *http.Request) (int, error) {
	l := Link{Code: r.PathValue("code")}
	// Link alheio e código inexistente respondem igual.
	err := a.db.QueryRow(r.Context(), `SELECT original_url,created_at,expires_at,last_accessed_at,click_count,`+statusColumn+`
 FROM urls WHERE code=$1 AND owner_subject=$2`, l.Code, r.Context().Value(subjectKey{})).Scan(&l.URL, &l.Created, &l.Expires, &l.Last, &l.Count, &l.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return 404, nil
	}
	if err != nil {
		return 503, err
	}
	if r.Method == "DELETE" {
		if err := Revoke(r.Context(), a.db, l.Code); err != nil {
			return 503, err
		}
		if l.Status != "revoked" {
			a.metrics.revoked.Inc()
		}
		w.WriteHeader(204)
		return 204, nil
	}
	l.Short = a.Base + "/" + l.Code
	return respond(w, 200, l)
}
func Revoke(ctx context.Context, p *pgxpool.Pool, c string) error {
	tag, err := p.Exec(ctx, "UPDATE urls SET revoked_at=coalesce(revoked_at,now()) WHERE code=$1", c)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}
func (a *App) redirect(w http.ResponseWriter, r *http.Request) (int, error) {
	code := r.PathValue("code")
	var dest string
	q := "UPDATE urls SET click_count=click_count+1,last_accessed_at=clock_timestamp() WHERE code=$1 AND revoked_at IS NULL AND expires_at>clock_timestamp() RETURNING original_url"
	if r.Method == "HEAD" {
		q = "SELECT original_url FROM urls WHERE code=$1 AND revoked_at IS NULL AND expires_at>now()"
	}
	err := a.db.QueryRow(r.Context(), q, code).Scan(&dest)
	if errors.Is(err, pgx.ErrNoRows) {
		var expired bool
		err = a.db.QueryRow(r.Context(), "SELECT expires_at<=now() FROM urls WHERE code=$1", code).Scan(&expired)
		if errors.Is(err, pgx.ErrNoRows) {
			return 404, nil
		}
		if expired {
			a.metrics.expired.Inc()
		}
		return 410, err
	}
	if err != nil {
		return 503, err
	}
	if r.Method == "GET" {
		a.metrics.redirects.Inc()
	}
	w.Header().Set("Location", location(dest))
	w.WriteHeader(302)
	return 302, nil
}
