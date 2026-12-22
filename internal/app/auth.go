package app

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"
)

const (
	sessionTTL = 7 * 24 * time.Hour
	flowTTL    = 10 * time.Minute
	loginError = "/?login=erro"
)

// Auth é o cliente OIDC. A descoberta do provedor só acontece no primeiro uso,
// para que os redirecionamentos não dependam dele.
// Auth is the OIDC client. Discovery runs on first use so redirects never
// depend on the identity provider.
type Auth struct {
	Issuer, ClientID, ClientSecret, OrgID string

	mu       sync.Mutex
	provider *oidc.Provider
}

func (o *Auth) discover() (*oidc.Provider, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.provider != nil {
		return o.provider, nil
	}
	// O contexto fica guardado no provedor para buscar as chaves depois.
	ctx := oidc.ClientContext(context.Background(), &http.Client{Timeout: 4 * time.Second})
	p, err := oidc.NewProvider(ctx, o.Issuer)
	if err != nil {
		return nil, err
	}
	o.provider = p
	return p, nil
}

func (o *Auth) config(p *oidc.Provider, base string) *oauth2.Config {
	scopes := []string{oidc.ScopeOpenID, "profile", "email"}
	if o.OrgID != "" {
		scopes = append(scopes, "urn:zitadel:iam:org:id:"+o.OrgID)
	}
	return &oauth2.Config{ClientID: o.ClientID, ClientSecret: o.ClientSecret, Endpoint: p.Endpoint(), RedirectURL: base + "/auth/callback", Scopes: scopes}
}

func (a *App) cookie(name, value string, ttl time.Duration) *http.Cookie {
	c := &http.Cookie{Name: name, Value: value, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: int(ttl.Seconds())}
	if strings.HasPrefix(a.Base, "https://") {
		c.Name, c.Secure = "__Host-"+name, true
	}
	if ttl <= 0 {
		c.MaxAge = -1
	}
	return c
}

func (a *App) readCookie(r *http.Request, name string) string {
	c, err := r.Cookie(a.cookie(name, "", 0).Name)
	if err != nil {
		return ""
	}
	return c.Value
}

func (a *App) authRoutes() {
	routes := map[string]endpoint{
		"GET /auth/login":    a.login,
		"GET /auth/callback": a.callback,
		"POST /auth/logout":  a.logout,
		"GET /api/v1/me":     a.me,
	}
	for pattern, fn := range routes {
		handler := a.wrap("auth", 1, fn)
		a.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			if a.Auth == nil {
				writeError(w, r, http.StatusNotFound)
				return
			}
			handler(w, r)
		})
	}
}

func redirectTo(w http.ResponseWriter, target string) (int, error) {
	w.Header().Set("Location", target)
	w.WriteHeader(http.StatusFound)
	return http.StatusFound, nil
}

func (a *App) login(w http.ResponseWriter, r *http.Request) (int, error) {
	p, err := a.Auth.discover()
	if err != nil {
		slog.Warn("Provedor de identidade indisponível / Identity provider unavailable")
		return redirectTo(w, loginError)
	}
	state, nonce, verifier := random(32), random(32), oauth2.GenerateVerifier()
	http.SetCookie(w, a.cookie("login", state+"."+nonce+"."+verifier, flowTTL))
	return redirectTo(w, a.Auth.config(p, a.Base).AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)))
}

func (a *App) callback(w http.ResponseWriter, r *http.Request) (int, error) {
	flow := strings.Split(a.readCookie(r, "login"), ".")
	http.SetCookie(w, a.cookie("login", "", 0))
	q := r.URL.Query()
	if len(flow) != 3 || flow[0] == "" || q.Get("state") != flow[0] || q.Get("code") == "" {
		return redirectTo(w, loginError)
	}
	p, err := a.Auth.discover()
	if err != nil {
		return redirectTo(w, loginError)
	}
	ctx := oidc.ClientContext(r.Context(), &http.Client{Timeout: 4 * time.Second})
	token, err := a.Auth.config(p, a.Base).Exchange(ctx, q.Get("code"), oauth2.VerifierOption(flow[2]))
	if err != nil {
		slog.Warn("Código de login recusado / Login code rejected")
		return redirectTo(w, loginError)
	}
	raw, _ := token.Extra("id_token").(string)
	id, err := p.Verifier(&oidc.Config{ClientID: a.Auth.ClientID}).Verify(ctx, raw)
	if err != nil || id.Nonce != flow[1] || id.Subject == "" {
		slog.Warn("Token de identidade inválido / Invalid ID token")
		return redirectTo(w, loginError)
	}
	var claims struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	if id.Claims(&claims) != nil {
		return redirectTo(w, loginError)
	}
	session := random(44)
	hash := sha256.Sum256([]byte(session))
	if _, err := a.db.Exec(r.Context(), "INSERT INTO sessions VALUES($1,$2,$3,$4,$5)", hash[:], id.Subject, claims.Email, claims.Name, time.Now().UTC().Add(sessionTTL)); err != nil {
		return 503, err
	}
	http.SetCookie(w, a.cookie("session", session, sessionTTL))
	return redirectTo(w, "/")
}

func (a *App) me(w http.ResponseWriter, r *http.Request) (int, error) {
	hash := sha256.Sum256([]byte(a.readCookie(r, "session")))
	var user struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	err := a.db.QueryRow(r.Context(), "SELECT name,email FROM sessions WHERE token_hash=$1 AND expires_at>now()", hash[:]).Scan(&user.Name, &user.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return 401, nil
	}
	if err != nil {
		return 503, err
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
	return 200, nil
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) (int, error) {
	if r.Header.Get("Origin") != a.Base {
		return 403, nil
	}
	hash := sha256.Sum256([]byte(a.readCookie(r, "session")))
	if _, err := a.db.Exec(r.Context(), "DELETE FROM sessions WHERE token_hash=$1", hash[:]); err != nil {
		return 503, err
	}
	http.SetCookie(w, a.cookie("session", "", 0))
	// Sem encerrar no provedor, "Entrar" voltaria direto para a mesma conta.
	var out struct {
		EndSession string `json:"end_session_url"`
	}
	if p, err := a.Auth.discover(); err == nil {
		var meta struct {
			End string `json:"end_session_endpoint"`
		}
		if p.Claims(&meta) == nil && meta.End != "" {
			out.EndSession = meta.End + "?" + url.Values{"client_id": {a.Auth.ClientID}, "post_logout_redirect_uri": {a.Base + "/"}}.Encode()
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
	return 200, nil
}
