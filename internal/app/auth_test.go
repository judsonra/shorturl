package app

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/coreos/go-oidc/v3/oidc/oidctest"
	"github.com/cucumber/godog"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

const fakeClient = "shorturl-teste"

// fakeIDP é um provedor OIDC mínimo que aprova o login sem tela.
type fakeIDP struct {
	URL   string
	key   *rsa.PrivateKey
	close func()

	mu              sync.Mutex
	codes           map[string]url.Values
	problem         string
	contasDistintas bool
}

func newFakeIDP(t require.TestingT) *fakeIDP {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	f := &fakeIDP{key: key, codes: map[string]url.Values{}}
	keys := &oidctest.Server{PublicKeys: []oidctest.PublicKey{{PublicKey: key.Public(), KeyID: "k1", Algorithm: oidc.RS256}}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"issuer": f.URL, "authorization_endpoint": f.URL + "/authorize", "token_endpoint": f.URL + "/token",
			"jwks_uri": f.URL + "/keys", "end_session_endpoint": f.URL + "/logout",
			"id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})
	mux.Handle("GET /keys", keys)
	mux.HandleFunc("GET /authorize", func(w http.ResponseWriter, r *http.Request) {
		back, code := f.approve(r.URL.Query())
		http.Redirect(w, r, back+"?"+url.Values{"code": {code}, "state": {r.URL.Query().Get("state")}}.Encode(), 302)
	})
	mux.HandleFunc("GET /logout", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, r.URL.Query().Get("post_logout_redirect_uri"), 302)
	})
	mux.HandleFunc("POST /token", f.token)
	srv := httptest.NewServer(mux)
	f.URL, f.close = srv.URL, srv.Close
	keys.SetIssuer(srv.URL)
	return f
}

func (f *fakeIDP) approve(q url.Values) (string, string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	code := random(16)
	f.codes[code] = q
	return q.Get("redirect_uri"), code
}

func (f *fakeIDP) token(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	q, ok := f.codes[r.FormValue("code")]
	delete(f.codes, r.FormValue("code"))
	sum := sha256.Sum256([]byte(r.FormValue("code_verifier")))
	if !ok || f.problem == "código recusado" || base64.RawURLEncoding.EncodeToString(sum[:]) != q.Get("code_challenge") {
		http.Error(w, `{"error":"invalid_grant"}`, 400)
		return
	}
	nonce, audience, expires := q.Get("nonce"), fakeClient, time.Now().Add(time.Hour)
	switch f.problem {
	case "nonce diferente":
		nonce = "outro"
	case "token de outra aplicação":
		audience = "outra"
	case "token vencido":
		expires = time.Now().Add(-time.Hour)
	}
	claims := fmt.Sprintf(`{"iss":%q,"aud":%q,"sub":"pessoa-1","email":"pessoa@example.org","name":"Pessoa Teste","nonce":%q,"exp":%d,"iat":%d}`, f.URL, audience, nonce, expires.Unix(), time.Now().Unix())
	if f.contasDistintas {
		claims = strings.Replace(claims, `"sub":"pessoa-1"`, `"sub":"`+random(24)+`"`, 1)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"access_token": "x", "token_type": "Bearer", "id_token": oidctest.SignIDToken(f.key, "k1", oidc.RS256, claims)})
}

func authSteps(s *godog.ScenarioContext, pool *pgxpool.Pool) {
	var idp *fakeIDP
	var a *App
	var w *httptest.ResponseRecorder
	var jar map[string]*http.Cookie
	var link string
	send := func(method, target, origin string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, target, nil)
		r.RemoteAddr = "198.51.100.77:1"
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		for _, c := range jar {
			r.AddCookie(c)
		}
		w = httptest.NewRecorder()
		a.ServeHTTP(w, r)
		for _, c := range w.Result().Cookies() {
			if c.MaxAge < 0 {
				delete(jar, c.Name)
			} else {
				jar[c.Name] = c
			}
		}
		return w
	}
	s.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		idp = newFakeIDP(godog.T(ctx))
		a = New(pool, baseURL, [3]int{1000, 1000, 1000}, nil)
		a.Auth = &Auth{Issuer: idp.URL, ClientID: fakeClient}
		jar = map[string]*http.Cookie{}
		return ctx, nil
	})
	s.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		idp.close()
		return ctx, nil
	})
	// authorize percorre o login até o retorno, sem chamar o callback.
	authorize := func(ctx context.Context) url.Values {
		t := require.New(godog.T(ctx))
		t.Equal(302, send("GET", "/auth/login", "").Code)
		target, err := url.Parse(w.Header().Get("Location"))
		t.NoError(err)
		_, code := idp.approve(target.Query())
		return url.Values{"code": {code}, "state": {target.Query().Get("state")}}
	}
	enter := func(ctx context.Context) {
		q := authorize(ctx)
		send("GET", "/auth/callback?"+q.Encode(), "")
		require.Equal(godog.T(ctx), "/", w.Header().Get("Location"))
	}
	s.Step("^inicio o login$", func() { send("GET", "/auth/login", "") })
	s.Step("^sou enviado ao provedor com código, PKCE, estado e nonce$", func(ctx context.Context) {
		t := require.New(godog.T(ctx))
		t.Equal(302, w.Code)
		target, err := url.Parse(w.Header().Get("Location"))
		t.NoError(err)
		q := target.Query()
		t.True(strings.HasPrefix(target.String(), idp.URL+"/authorize?"))
		t.Equal("code", q.Get("response_type"))
		t.Equal("S256", q.Get("code_challenge_method"))
		t.Equal(baseURL+"/auth/callback", q.Get("redirect_uri"))
		for _, key := range []string{"code_challenge", "state", "nonce"} {
			t.NotEmpty(q.Get(key), key)
		}
	})
	s.Step("^entro com uma conta válida$", enter)
	s.Step("^que entrei com uma conta válida$", enter)
	s.Step("^volto à página inicial com uma sessão protegida$", func(ctx context.Context) {
		t := require.New(godog.T(ctx))
		c := jar["__Host-session"]
		t.NotNil(c)
		t.True(c.HttpOnly && c.Secure)
		t.Equal(http.SameSiteLaxMode, c.SameSite)
	})
	s.Step("^consulto o meu nome e e-mail$", func(ctx context.Context) {
		require.Equal(godog.T(ctx), 200, send("GET", "/api/v1/me", "").Code)
		require.JSONEq(godog.T(ctx), `{"name":"Pessoa Teste","email":"pessoa@example.org"}`, w.Body.String())
	})
	s.Step("^o provedor me devolve com (.*)$", func(ctx context.Context, problem string) {
		var q url.Values
		if problem != "nenhum login iniciado" {
			q = authorize(ctx)
		} else {
			q = url.Values{"code": {"x"}, "state": {"y"}}
		}
		switch problem {
		case "estado diferente":
			q.Set("state", "outro")
		case "acesso negado pela pessoa":
			q = url.Values{"error": {"access_denied"}, "state": {q.Get("state")}}
		default:
			idp.problem = problem
		}
		send("GET", "/auth/callback?"+q.Encode(), "")
	})
	s.Step("^volto à página inicial com aviso de falha e sem sessão$", func(ctx context.Context) {
		t := require.New(godog.T(ctx))
		t.Equal(302, w.Code)
		t.Equal(loginError, w.Header().Get("Location"))
		t.Nil(jar["__Host-session"])
	})
	s.Step("^a sessão vence$", func(ctx context.Context) {
		_, err := pool.Exec(ctx, "UPDATE sessions SET expires_at=now()-interval '1 second' WHERE subject='pessoa-1'")
		require.NoError(godog.T(ctx), err)
	})
	s.Step("^a consulta da minha conta retorna (\\d+)$", func(ctx context.Context, status int) {
		require.Equal(godog.T(ctx), status, send("GET", "/api/v1/me", "").Code)
	})
	var kept *http.Cookie
	var logout string
	s.Step("^saio$", func() {
		kept = jar["__Host-session"]
		logout = send("POST", "/auth/logout", baseURL).Body.String()
	})
	s.Step("^a sessão deixa de valer no servidor$", func(ctx context.Context) {
		jar["__Host-session"] = kept
		require.Equal(godog.T(ctx), 401, send("GET", "/api/v1/me", "").Code)
	})
	s.Step("^recebo o endereço para encerrar a sessão no provedor$", func(ctx context.Context) {
		require.Contains(godog.T(ctx), logout, idp.URL+"/logout?client_id="+fakeClient)
	})
	var refused int
	s.Step("^um pedido de saída chega de outra origem$", func() { refused = send("POST", "/auth/logout", "https://outro.test").Code })
	s.Step("^a resposta é 403 e a sessão continua válida$", func(ctx context.Context) {
		require.Equal(godog.T(ctx), 403, refused)
		require.Equal(godog.T(ctx), 200, send("GET", "/api/v1/me", "").Code)
	})
	s.Step("^que o provedor de identidade está fora do ar$", func(ctx context.Context) {
		a.Auth = &Auth{Issuer: "http://127.0.0.1:1", ClientID: fakeClient}
		link = random(8)
		_, err := pool.Exec(ctx, "INSERT INTO urls(code,original_url,management_token_hash,created_at,expires_at) VALUES($1,$2,'x',now(),now()+interval '1 day')", link, publicURL)
		require.NoError(godog.T(ctx), err)
	})
	s.Step("^os links curtos continuam redirecionando$", func(ctx context.Context) {
		require.Equal(godog.T(ctx), 302, send("GET", "/"+link, "").Code)
	})
	s.Step("^que o serviço está sem provedor de identidade$", func() { a.Auth = nil })
}
