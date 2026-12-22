package app

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/cucumber/godog"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"
)

func TestTarget(t *testing.T) {
	for _, s := range []string{"", "ftp://a", "http://localhost", "http://127.0.0.1", "https://[::1]", "https://user@host.com", "https://short.test/x", "http://10.2.3.4", "http://2130706433", "https://a.com/" + strings.Repeat("a", 4096)} {
		require.False(t, valid(s, "short.test"), s)
	}
	require.True(t, valid("https://example.org/a?x=3#abc", "short.test"))
}
func TestFlows(t *testing.T) {
	if testing.Short() {
		t.Skip("integração")
	}
	ctx := context.Background()
	db, err := postgres.Run(ctx, "postgres:17-alpine", postgres.BasicWaitStrategies())
	require.NoError(t, err)
	defer db.Terminate(ctx)
	dsn, err := db.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)
	cfg, err := pgxpool.ParseConfig(dsn)
	require.NoError(t, err)
	cfg.ConnConfig.Tracer = Tracer{}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	require.NoError(t, err)
	defer pool.Close()
	require.NoError(t, Migrate(pool))
	a := New(pool, "https://short.test", [3]int{100, 100, 5000}, nil)
	b := New(pool, "https://short.test", [3]int{100, 100, 5000}, nil)
	session := signIn(t, pool)
	call := func(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.AddCookie(session)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	var link map[string]any
	var path, api string
	create := func() error {
		w := call(a, "POST", "/api/v1/urls", `{"url":"https://example.org/doc"}`)
		if w.Code != 201 {
			return fmt.Errorf("criação %d %s", w.Code, w.Body)
		}
		if err := json.Unmarshal(w.Body.Bytes(), &link); err != nil {
			return err
		}
		path = "/" + link["code"].(string)
		api = "/api/v1/urls" + path
		if len(path) != 9 || link["management_url"] != nil || link["click_count"] != float64(0) {
			return fmt.Errorf("resposta inválida")
		}
		return nil
	}
	binary := buildCLI(t)
	var clientID atomic.Uint32
	suite := godog.TestSuite{Options: &godog.Options{Format: "progress", Paths: []string{"../../features/api"}, TestingT: t, Strict: true}, ScenarioInitializer: func(s *godog.ScenarioContext) {
		contractSteps(s, pool, dsn, clientID.Add(1))
		cliSteps(s, binary, dsn, &path)
		authSteps(s, pool)
		accessSteps(s, pool)
		listSteps(s, pool)
		passosDestino(s, pool)
		s.Step(`^a gestão indica "(.*)"$`, func(ctx context.Context, status string) {
			w := call(b, "GET", api, "")
			var data Link
			require.Equal(godog.T(ctx), 200, w.Code)
			require.NoError(godog.T(ctx), json.Unmarshal(w.Body.Bytes(), &data))
			require.Equal(godog.T(ctx), status, data.Status)
		})
		var localized *httptest.ResponseRecorder
		s.Step(`^consulto um código inválido com idioma "(.*)"$`, func(pref string) error {
			req := httptest.NewRequest("GET", "/bad", nil)
			req.Header.Set("Accept-Language", pref)
			localized = httptest.NewRecorder()
			a.ServeHTTP(localized, req)
			return nil
		})
		s.Step(`^recebo 404 em "(.*)" com a mensagem "(.*)"$`, func(lang, msg string) error {
			if localized.Code != 404 || localized.Header().Get("Content-Language") != lang || strings.TrimSpace(localized.Body.String()) != msg {
				return fmt.Errorf("obtido %d %q %q", localized.Code, localized.Header().Get("Content-Language"), localized.Body.String())
			}
			return nil
		})
		s.Step("^crio um link válido$", create)
		s.Step("^o operador invalida o código$", func() error { return Revoke(ctx, pool, path[1:]) })
		var offline *App
		s.Step("^uma réplica perde o acesso ao banco$", func() error {
			broken, e := pgxpool.New(ctx, dsn)
			if e != nil {
				return e
			}
			offline = New(broken, "https://short.test", [3]int{10, 10, 10}, nil)
			broken.Close()
			return nil
		})
		s.Step("^essa réplica sinaliza indisponibilidade$", func() error {
			if call(offline, "GET", path, "").Code != 503 || call(offline.Monitor, "GET", "/health/ready", "").Code != 503 {
				return fmt.Errorf("servidor indisponível")
			}
			return nil
		})
		// Confere as métricas usadas pelos alertas do Prometheus.
		checkMetrics := func(h *App, want ...string) error {
			body := call(h.Monitor, "GET", "/metrics", "").Body.String()
			for _, line := range want {
				if !strings.Contains(body, line+"\n") {
					var got []string
					for _, l := range strings.Split(body, "\n") {
						if strings.HasPrefix(l, "shorturl_db_errors_total") || strings.HasPrefix(l, "shorturl_http_requests_total") {
							got = append(got, l)
						}
					}
					return fmt.Errorf("esperado %q, obtido %q", line, got)
				}
			}
			return nil
		}
		var abandoned *App
		s.Step("^o visitante desiste antes da consulta$", func() error {
			abandoned = New(pool, "https://short.test", [3]int{10, 10, 5000}, nil)
			gone, cancel := context.WithCancel(ctx)
			cancel()
			abandoned.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", path, nil).WithContext(gone))
			return nil
		})
		s.Step("^o visitante desiste enquanto o banco processa$", func() error {
			abandoned = New(pool, "https://short.test", [3]int{10, 10, 5000}, nil)
			tx, e := pool.Begin(ctx)
			if e != nil {
				return e
			}
			defer tx.Rollback(ctx)
			if _, e = tx.Exec(ctx, "SELECT 1 FROM urls WHERE code=$1 FOR UPDATE", path[1:]); e != nil {
				return e
			}
			gone, cancel := context.WithCancel(ctx)
			defer cancel()
			done := make(chan struct{})
			go func() {
				defer close(done)
				abandoned.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", path, nil).WithContext(gone))
			}()
			// Só cancela quando a consulta estiver de fato esperando a linha bloqueada.
			waiting := false
			for deadline := time.Now().Add(3 * time.Second); !waiting && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
				if e = pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE wait_event_type='Lock' AND query LIKE 'UPDATE urls SET click_count%')").Scan(&waiting); e != nil {
					return e
				}
			}
			cancel()
			<-done
			if !waiting {
				return fmt.Errorf("a consulta não chegou a esperar o banco")
			}
			return nil
		})
		s.Step("^a desistência é medida sem contar como falha de banco nem erro 5xx$", func() error {
			return checkMetrics(abandoned, "shorturl_db_errors_total 0", `shorturl_http_requests_total{route="redirect",status="499"} 1`)
		})
		s.Step("^a falha de banco é contada com erro 503$", func() error {
			if code := call(offline, "GET", path, "").Code; code != 503 {
				return fmt.Errorf("esperado 503, obtido %d", code)
			}
			return checkMetrics(offline, "shorturl_db_errors_total 1", `shorturl_http_requests_total{route="redirect",status="503"} 1`)
		})
		s.Step("^consulto apenas os cabeçalhos$", func() error {
			if call(a, "HEAD", path, "").Code != 302 {
				return fmt.Errorf("HEAD")
			}
			return nil
		})
		s.Step("^faço (\\d+) acessos simultâneos entre duas réplicas$", func(n int) error {
			var wg sync.WaitGroup
			for i := 0; i < n; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					h := a
					if i%2 == 1 {
						h = b
					}
					if w := call(h, "GET", path, ""); w.Code != 302 || w.Header().Get("Location") != "https://example.org/doc" {
						t.Errorf("redirecionamento %d", w.Code)
					}
				}()
			}
			wg.Wait()
			return nil
		})
		s.Step("^o contador mostra (\\d+)$", func(n int) error {
			w := call(b, "GET", api, "")
			var data map[string]any
			if json.Unmarshal(w.Body.Bytes(), &data) != nil || data["click_count"] != float64(n) {
				return fmt.Errorf("contador %s", w.Body)
			}
			return nil
		})
		s.Step("^invalido o link$", func() error {
			for range 2 {
				if call(a, "DELETE", api, "").Code != 204 {
					return fmt.Errorf("invalidar")
				}
			}
			return nil
		})
		s.Step("^a validade termina$", func() error {
			_, e := pool.Exec(ctx, "update urls set created_at=now()-interval '2 days', expires_at=now()-interval '1 day' where code=$1", path[1:])
			return e
		})
		s.Step("^o acesso retorna (\\d+)$", func(status int) error {
			if call(b, "GET", path, "").Code != status {
				return fmt.Errorf("status")
			}
			return nil
		})
		s.Step("^a criação com (.*) retorna (\\d+)$", func(body string, status int) error {
			if call(a, "POST", "/api/v1/urls", body).Code != status {
				return fmt.Errorf("validação")
			}
			return nil
		})
		s.Step("^outra conta não consegue gerenciar o link$", func() error {
			for _, m := range []string{"GET", "DELETE"} {
				r := httptest.NewRequest(m, api, nil)
				r.AddCookie(signIn(t, pool))
				w := httptest.NewRecorder()
				b.ServeHTTP(w, r)
				if w.Code != 404 {
					return fmt.Errorf("acesso indevido: %d", w.Code)
				}
			}
			return nil
		})
		s.Step("^a cota compartilhada bloqueia nova criação$", func() error {
			h := New(pool, "https://short.test", [3]int{1, 1, 1}, nil)
			if call(h, "POST", "/api/v1/urls", "{}").Code != 429 {
				return fmt.Errorf("limite")
			}
			return nil
		})
		var visitor http.Handler
		var visits []int
		visit := func(route string) int {
			r := httptest.NewRequest("GET", route, nil)
			r.RemoteAddr = "198.51.100.5:80"
			w := httptest.NewRecorder()
			visitor.ServeHTTP(w, r)
			return w.Code
		}
		s.Step(`^um visitante com cota de 1 acesso pede "(.*)" (\d+) vezes$`, func(route string, n int) error {
			if _, e := pool.Exec(ctx, "DELETE FROM rate_limits"); e != nil {
				return e
			}
			visitor = New(pool, "https://short.test", [3]int{1, 1, 1}, nil)
			visits = nil
			for range n {
				visits = append(visits, visit(route))
			}
			return nil
		})
		s.Step(`^todos os pedidos recebem (\d+)$`, func(status int) error {
			for _, got := range visits {
				if got != status {
					return fmt.Errorf("esperado %d em todos, obtido %v", status, visits)
				}
			}
			return nil
		})
		s.Step(`^o último pedido recebe (\d+)$`, func(status int) error {
			if got := visits[len(visits)-1]; got != status {
				return fmt.Errorf("esperado %d, obtido %d", status, got)
			}
			return nil
		})
		s.Step(`^o visitante ainda consegue abrir o link$`, func() error {
			if got := visit(path); got != 302 {
				return fmt.Errorf("esperado 302, obtido %d", got)
			}
			return nil
		})
		createFrom := func(ip string) int {
			h := New(pool, "https://short.test", [3]int{1, 1, 1}, nil)
			h.Trusted = []netip.Addr{netip.MustParseAddr("10.0.0.2")}
			r := httptest.NewRequest("POST", "/api/v1/urls", strings.NewReader(`{"url":"https://example.org/doc"}`))
			r.RemoteAddr = "10.0.0.2:80"
			r.Header.Set("X-Forwarded-For", ip)
			// Cada pedido usa uma conta nova para medir apenas a cota da rede.
			r.AddCookie(signIn(t, pool))
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			return w.Code
		}
		s.Step(`^"(.*)" esgota a cota de criação$`, func(ip string) error {
			if code := createFrom(ip); code != 201 {
				return fmt.Errorf("primeira criação: esperado 201, obtido %d", code)
			}
			return nil
		})
		s.Step(`^a criação a partir de "(.*)" retorna (\d+)$`, func(ip string, status int) error {
			if code := createFrom(ip); code != status {
				return fmt.Errorf("criação de %s: esperado %d, obtido %d", ip, status, code)
			}
			return nil
		})
	}}
	require.Zero(t, suite.Run())
	require.NoError(t, create())
	require.Equal(t, 302, call(a, "HEAD", path, "").Code)
	require.Equal(t, 404, call(a, "GET", "/abcdefgh", "").Code)
	require.NoError(t, Revoke(ctx, pool, path[1:]))
	require.ErrorIs(t, Revoke(ctx, pool, "missing"), pgx.ErrNoRows)
	future := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	require.Equal(t, 201, call(a, "POST", "/api/v1/urls", fmt.Sprintf(`{"url":"https://example.com","expires_at":"%s"}`, future)).Code)
	require.Equal(t, 404, call(a, "GET", "/api/v1/urls/missing", "").Code)
	require.Equal(t, 410, call(b, "GET", path, "").Code)
	for _, route := range []string{"/metrics", "/health/live", "/health/ready"} {
		require.Equal(t, 200, call(a.Monitor, "GET", route, "").Code)
	}
	if mode := os.Getenv("SUITE"); mode != "" {
		require.NoError(t, create())
		a = New(pool, "https://short.test", [3]int{1000, 1000, 100000}, Site(os.DirFS("../../web/dist")))
		if mode == "gui" {
			a.Trusted = []netip.Addr{netip.MustParseAddr("127.0.0.1")}
			idp := newFakeIDP(t)
			idp.contasDistintas = true
			defer idp.close()
			a.Auth = &Auth{Issuer: idp.URL, ClientID: fakeClient}
		}
		srv := httptest.NewServer(a)
		defer srv.Close()
		a.Base = srv.URL
		cmd := exec.Command("npm", "run", "e2e")
		cmd.Dir = "../../web"
		if mode == "load" {
			cmd = exec.Command("bash", "tests/load/run.sh")
			cmd.Dir = "../.."
		}
		cmd.Env = append(os.Environ(), "TEST_BASE="+srv.URL, "TEST_PATH="+path)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		require.NoError(t, cmd.Run())
	}
	pool.Close()
	require.Equal(t, 503, call(a, "GET", path, "").Code)

}

func TestSiteAndProxy(t *testing.T) {
	site := Site(fstest.MapFS{"index.html": {Data: []byte("app")}, "assets/main.js": {Data: []byte("code")}})
	for route, want := range map[string]int{"/": 200, "/manage/abcdefgh": 200, "/links": 200, "/assets/main.js": 200, "/api/v1": 404} {
		w := httptest.NewRecorder()
		site.ServeHTTP(w, httptest.NewRequest("GET", route, nil))
		require.Equal(t, want, w.Code, route)
	}
	a := App{}
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "10.0.0.2:80"
	r.Header.Set("X-Forwarded-For", "1.1.1.1, 8.8.8.8")
	require.Equal(t, "10.0.0.2", a.client(r))
	a.Trusted = []netip.Addr{netip.MustParseAddr("10.0.0.2")}
	require.Equal(t, "8.8.8.8", a.client(r))
	require.False(t, valid("http://192.0.2.1", ""))
	require.True(t, valid("https://8.8.8.8", ""))
}

func TestPublicPages(t *testing.T) {
	site := Site(fstest.MapFS{"index.html": {Data: []byte("app")}})
	a := New(nil, "", [3]int{}, site)
	for _, path := range []string{"/privacy", "/terms", "/abuse"} {
		w := httptest.NewRecorder()
		a.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		require.Equal(t, 200, w.Code, path)
		require.Equal(t, "app", w.Body.String())
	}
	for _, path := range []string{"/privacy1", "/terms123", "/abuse123"} {
		_, pattern := a.mux.Handler(httptest.NewRequest("GET", path, nil))
		require.Equal(t, "GET /{code}", pattern, path)
	}
}
