package app

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/cucumber/godog"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

// signIn cria uma sessão válida para uma conta nova.
func signIn(t require.TestingT, pool *pgxpool.Pool) *http.Cookie {
	token := random(44)
	hash := sha256.Sum256([]byte(token))
	_, err := pool.Exec(context.Background(), "INSERT INTO sessions VALUES($1,$2,'teste@example.org','Teste',now()+interval '1 hour')", hash[:], "conta-"+token[:16])
	require.NoError(t, err)
	return &http.Cookie{Name: "__Host-session", Value: token}
}

func accessSteps(s *godog.ScenarioContext, pool *pgxpool.Pool) {
	var a *App
	var session *http.Cookie
	var subject string
	var w *httptest.ResponseRecorder
	var link Link
	send := func(method, target, ip, origin string, cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, target, strings.NewReader(`{"url":"https://example.org/doc"}`))
		r.RemoteAddr = ip + ":1"
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w = httptest.NewRecorder()
		a.ServeHTTP(w, r)
		return w
	}
	s.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		a = New(pool, baseURL, [3]int{1000, 1000, 1000}, nil)
		session = signIn(godog.T(ctx), pool)
		return ctx, nil
	})
	status := func(ctx context.Context, want int) { require.Equal(godog.T(ctx), want, w.Code) }
	s.Step("^um link criado por uma conta$", func(ctx context.Context) {
		send("POST", collection, "203.0.113.9", baseURL, session)
		status(ctx, 201)
		require.NoError(godog.T(ctx), json.Unmarshal(w.Body.Bytes(), &link))
		require.NoError(godog.T(ctx), pool.QueryRow(ctx, "SELECT owner_subject FROM urls WHERE code=$1", link.Code).Scan(&subject))
	})
	s.Step("^tento (criar|consultar|invalidar) um link sem sessão$", func(operation string) {
		method, target := "POST", collection
		if operation != "criar" {
			method, target = map[string]string{"consultar": "GET", "invalidar": "DELETE"}[operation], collection+"/Abcd1234"
		}
		send(method, target, "203.0.113.10", "", nil)
	})
	s.Step(`^a resposta de acesso é (\d+)$`, status)
	s.Step("^um visitante sem sessão abre o link$", func() { send("GET", "/"+link.Code, "203.0.113.11", "", nil) })
	s.Step("^outro site tenta criar um link com a minha sessão$", func() {
		send("POST", collection, "203.0.113.12", "https://outro.short.test", session)
	})
	s.Step("^uma cota de uma criação por minuto$", func() { a.limits[0] = 1 })
	s.Step("^a mesma conta cria links a partir de duas redes$", func(ctx context.Context) {
		send("POST", collection, "203.0.113.13", "", session)
		status(ctx, 201)
		send("POST", collection, "203.0.113.14", "", session)
	})
	s.Step("^o operador bloqueia a conta desse link$", func(ctx context.Context) {
		require.NoError(godog.T(ctx), Block(ctx, pool, link.Code))
	})
	s.Step(`^os links da conta retornam (\d+)$`, func(ctx context.Context, want int) {
		send("GET", "/"+link.Code, "203.0.113.15", "", nil)
		status(ctx, want)
	})
	s.Step("^a sessão da conta deixa de valer$", func(ctx context.Context) {
		send("POST", collection, "203.0.113.16", "", session)
		status(ctx, 401)
	})
	s.Step("^a conta não consegue entrar de novo$", func(ctx context.Context) {
		idp := newFakeIDP(godog.T(ctx))
		defer idp.close()
		a.Auth = &Auth{Issuer: idp.URL, ClientID: fakeClient}
		// O provedor falso sempre devolve a mesma pessoa.
		_, err := pool.Exec(ctx, "INSERT INTO blocked_accounts(subject) VALUES('pessoa-1')")
		require.NoError(godog.T(ctx), err)
		defer pool.Exec(context.Background(), "DELETE FROM blocked_accounts WHERE subject='pessoa-1'")
		require.NotEmpty(godog.T(ctx), subject)
		start := send("GET", "/auth/login", "203.0.113.17", "", nil)
		target := start.Header().Get("Location")
		client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		res, err := client.Get(target)
		require.NoError(godog.T(ctx), err)
		defer res.Body.Close()
		back := strings.TrimPrefix(res.Header.Get("Location"), baseURL)
		send("GET", back, "203.0.113.17", "", start.Result().Cookies()[0])
		require.Equal(godog.T(ctx), loginError, w.Header().Get("Location"))
	})
}
