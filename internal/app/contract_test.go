package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing/fstest"
	"time"

	"github.com/cucumber/godog"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

const collection = "/api/v1/urls"
const baseURL = "https://short.test"
const publicURL = "https://example.org/doc"

func twoYears(start time.Time) time.Time {
	end := start.AddDate(2, 0, 0)
	if start.Month() == time.February && start.Day() == 29 {
		end = end.AddDate(0, 0, -1)
	}
	return end
}

func contractSteps(s *godog.ScenarioContext, pool *pgxpool.Pool, dsn string, id uint32) {
	site := Site(fstest.MapFS{"index.html": {Data: []byte("aplicação")}, "assets/main.js": {Data: []byte("script")}})
	a := New(pool, baseURL, [3]int{20, 20, 20}, site)
	ip := fmt.Sprintf("198.18.%d.%d", id/256, id%256)
	var forwarded, lang, token, path, api, dest string
	var w *httptest.ResponseRecorder
	var link Link
	var requested, started time.Time
	var codes []int
	var session *http.Cookie
	s.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		session = signIn(godog.T(ctx), pool)
		return ctx, nil
	})
	send := func(h http.Handler, method, route, body, key string) int {
		r := httptest.NewRequest(method, route, strings.NewReader(body))
		r.RemoteAddr = ip + ":8080"
		r.Header.Set("Content-Type", "application/json")
		if key != "" {
			r.Header.Set("Authorization", "Bearer "+key)
		}
		r.Header.Set("Accept-Language", lang)
		r.Header.Set("X-Forwarded-For", forwarded)
		r.AddCookie(session)
		w = httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	post := func(body string) int { return send(a, "POST", collection, body, "") }
	create := func(ctx context.Context, url string) {
		t := require.New(godog.T(ctx))
		dest = url
		started = time.Now().UTC().Truncate(time.Microsecond)
		t.Equal(201, post(fmt.Sprintf(`{"url":%q}`, url)))
		t.Equal("application/json", w.Header().Get("Content-Type"))
		t.NoError(json.Unmarshal(w.Body.Bytes(), &link))
		path = "/" + link.Code
		api = collection + path
		_, token, _ = strings.Cut(link.Management, "#")
		t.Regexp("^[a-zA-Z0-9]{44}$", token)
	}
	manage := func(ctx context.Context) Link {
		t := require.New(godog.T(ctx))
		t.Equal(200, send(a, "GET", api, "", token))
		var data Link
		t.NoError(json.Unmarshal(w.Body.Bytes(), &data))
		t.NotContains(w.Body.String(), "management_url")
		t.NotContains(w.Body.String(), token)
		data.Created = data.Created.UTC()
		data.Expires = data.Expires.UTC()
		return data
	}
	visit := func() int { return send(a, "GET", path, "", "") }
	revoke := func() int { return send(a, "DELETE", api, "", token) }
	s.Step("^encurto um destino público$", func(ctx context.Context) { create(ctx, publicURL) })
	s.Step(`^um link para "(.*)"$`, create)
	s.Step("^recebo os dados do link ativo sem acessos, válido por dois anos$", func(ctx context.Context) {
		t := require.New(godog.T(ctx))
		t.Regexp("^[a-zA-Z0-9]{8}$", link.Code)
		t.WithinRange(link.Created, started, time.Now().UTC())
		t.Equal(twoYears(link.Created), link.Expires)
		t.Equal(publicURL, link.URL)
		t.Equal(baseURL+path, link.Short)
		t.Equal("active", link.Status)
		t.Zero(link.Count)
		t.Nil(link.Last)
		t.JSONEq(fmt.Sprintf(`{"code":%q,"url":%q,"short_url":%q,"management_url":%q,"created_at":%q,"expires_at":%q,"last_accessed_at":null,"click_count":0,"status":"active"}`, link.Code, publicURL, link.Short, link.Management, link.Created.Format(time.RFC3339Nano), link.Expires.Format(time.RFC3339Nano)), w.Body.String())
	})
	s.Step("^a chave só aparece no fragmento do endereço de gestão da criação$", func(ctx context.Context) {
		t := require.New(godog.T(ctx))
		t.Equal(baseURL+"/manage"+path+"#"+token, link.Management)
		t.Equal(1, strings.Count(w.Body.String(), token))
		expected := link
		expected.Management = ""
		t.Equal(expected, manage(ctx))
	})
	s.Step("^solicito vencimento daqui a dois anos$", func() {
		requested = twoYears(time.Now().UTC().Truncate(time.Microsecond))
		post(fmt.Sprintf(`{"url":%q,"expires_at":%q}`, publicURL, requested.Format(time.RFC3339Nano)))
	})
	s.Step("^a criação preserva o instante solicitado$", func(ctx context.Context) {
		t := require.New(godog.T(ctx))
		t.Equal(201, w.Code)
		t.NoError(json.Unmarshal(w.Body.Bytes(), &link))
		t.Equal(requested, link.Expires)
	})
	s.Step(`^envio uma criação com (URL|corpo) de (\d+) bytes$`, func(field string, n int) {
		url := publicURL
		if field == "URL" {
			url += strings.Repeat("a", n-len(url))
		}
		body := fmt.Sprintf(`{"url":%q}`, url)
		if field == "corpo" {
			body += strings.Repeat(" ", n-len(body))
		}
		post(body)
	})
	s.Step(`^a resposta HTTP é (\d+)$`, func(ctx context.Context, status int) { require.Equal(godog.T(ctx), status, w.Code) })
	s.Step("^visito o endereço curto$", func(ctx context.Context) { require.Equal(godog.T(ctx), 302, visit()) })
	s.Step("^recebo 302 com Location igual ao destino e Cache-Control no-store$", func(ctx context.Context) {
		t := require.New(godog.T(ctx))
		t.Equal(302, w.Code)
		t.Equal(dest, w.Header().Get("Location"))
		t.Equal("no-store", w.Header().Get("Cache-Control"))
	})
	s.Step(`^sou encaminhado para "(.*)"$`, func(ctx context.Context, address string) {
		require.Equal(godog.T(ctx), address, w.Header().Get("Location"))
		// A gestão preserva o endereço como foi digitado.
		require.Equal(godog.T(ctx), dest, manage(ctx).URL)
	})
	s.Step("^a gestão mostra os dados originais, um acesso e o instante da visita$", func(ctx context.Context) {
		t := require.New(godog.T(ctx))
		got := manage(ctx)
		t.NotNil(got.Last)
		t.WithinRange(*got.Last, link.Created, time.Now().UTC())
		link.Management = ""
		link.Count = 1
		link.Last = got.Last
		t.Equal(link, got)
	})
	s.Step("^solicito duas invalidações$", func() { codes = []int{revoke(), revoke()} })
	s.Step(`^ambas retornam 204 e a gestão indica "(.*)"$`, func(ctx context.Context, status string) {
		require.Equal(godog.T(ctx), []int{204, 204}, codes)
		require.Equal(godog.T(ctx), status, manage(ctx).Status)
	})
	s.Step("^tento gerenciar com (chave ausente|código inexistente)$", func(condition string) {
		if condition == "chave ausente" {
			token = ""
		} else {
			api = collection + "/Missing1"
		}
		codes = []int{send(a, "GET", api, "", token), revoke()}
	})
	s.Step("^consulta e invalidação retornam 403$", func(ctx context.Context) { require.Equal(godog.T(ctx), []int{403, 403}, codes) })

	s.Step(`^solicito a página "(.*)"$`, func(route string) { send(a, "GET", route, "", "") })
	s.Step(`^o site responde (\d+) com "(.*)"$`, func(ctx context.Context, status int, body string) {
		require.Equal(godog.T(ctx), status, w.Code)
		require.Equal(godog.T(ctx), body, strings.TrimSpace(w.Body.String()))
	})
	s.Step("^os cabeçalhos restringem referenciador, detecção de tipo e conteúdo$", func(ctx context.Context) {
		t := require.New(godog.T(ctx))
		t.Equal(200, w.Code)
		t.Equal("no-referrer", w.Header().Get("Referrer-Policy"))
		t.Equal("nosniff", w.Header().Get("X-Content-Type-Options"))
		t.ElementsMatch([]string{"default-src 'self'", "style-src 'self' 'unsafe-inline'", "frame-ancestors 'none'", "base-uri 'none'"}, strings.Split(w.Header().Get("Content-Security-Policy"), "; "))
	})
	s.Step(`^consulto o monitor em "(.*)"$`, func(route string) { send(a.Monitor, "GET", route, "", "") })
	s.Step("^invalido esse endereço e consulto /metrics$", func(ctx context.Context) {
		require.Equal(godog.T(ctx), 204, revoke())
		require.Equal(godog.T(ctx), 200, send(a.Monitor, "GET", "/metrics", "", ""))
	})
	s.Step(`^/metrics registra uma ocorrência em "(.*)"$`, func(ctx context.Context, name string) {
		require.Equal(godog.T(ctx), 200, send(a.Monitor, "GET", "/metrics", "", ""))
		require.Contains(godog.T(ctx), strings.Split(w.Body.String(), "\n"), name+" 1")
	})
	s.Step("^os contadores registram uma criação, um redirecionamento e uma invalidação$", func(ctx context.Context) {
		lines := strings.Split(w.Body.String(), "\n")
		for _, name := range []string{"urls_created_total", "redirects_total", "urls_revoked_total", `http_requests_total{route="redirect",status="302"}`} {
			require.Contains(godog.T(ctx), lines, "shorturl_"+name+" 1")
		}
	})

	const validBody = `{"url":"https://example.org"}`
	routes := map[string]func() int{
		"criação":          func() int { return post(validBody) },
		"gestão":           func() int { return send(a, "GET", api, "", token) },
		"redirecionamento": visit,
	}
	success := map[string]int{"criação": 201, "gestão": 200, "redirecionamento": 302}
	var used string
	s.Step("^uma cota de uma requisição por rota$", func(ctx context.Context) {
		create(ctx, publicURL)
		ip = "198.19." + strings.TrimPrefix(ip, "198.18.")
		a.limits = [3]int{1, 1, 1}
		// Conta nova: a criação acima não entra na cota medida.
		session = signIn(godog.T(ctx), pool)
		// Não iniciar a sequência na virada da janela do PostgreSQL.
		var second float64
		require.NoError(godog.T(ctx), pool.QueryRow(ctx, "select extract(second from now())::float8").Scan(&second))
		if second >= 58 {
			time.Sleep(time.Duration((60 - second) * float64(time.Second)))
		}
	})
	s.Step("^consumo a cota de (criação|gestão|redirecionamento)$", func(ctx context.Context, route string) {
		used = route
		require.Equal(godog.T(ctx), success[route], routes[route]())
	})
	s.Step("^a repetição retorna 429 e as demais rotas continuam disponíveis$", func(ctx context.Context) {
		require.Equal(godog.T(ctx), 429, routes[used]())
		for route, call := range routes {
			if route != used {
				require.Equal(godog.T(ctx), success[route], call(), route)
			}
		}
	})
	s.Step("^mudo apenas o último IP de X-Forwarded-For via origem (confiável|não confiável)$", func(ctx context.Context, origin string) {
		a.Trusted = []netip.Addr{netip.MustParseAddr("10.0.0.5")}
		if origin == "confiável" {
			a.Trusted = []netip.Addr{netip.MustParseAddr(ip)}
		}
		forwarded = "192.0.2.1, 203.0.113.1"
		session = signIn(godog.T(ctx), pool)
		require.Equal(godog.T(ctx), 201, post(validBody))
		forwarded = "192.0.2.1, 203.0.113.2"
		session = signIn(godog.T(ctx), pool)
		post(validBody)
	})
	s.Step(`^solicito em "(.*)" uma operação com (.*)$`, func(ctx context.Context, language, failure string) {
		lang = language
		switch failure {
		case "destino inválido":
			post("{}")
		case "chave errada":
			create(ctx, publicURL)
			send(a, "GET", api, "", "errada")
		case "link vencido":
			create(ctx, publicURL)
			_, err := pool.Exec(ctx, "update urls set created_at=now()-interval '2 days', expires_at=now()-interval '1 day' where code=$1", link.Code)
			require.NoError(godog.T(ctx), err)
			visit()
		case "link invalidado":
			create(ctx, publicURL)
			require.Equal(godog.T(ctx), 204, revoke())
			visit()
		case "cota esgotada":
			a.limits[0] = 0
			post(validBody)
		case "banco inacessível":
			broken, err := pgxpool.New(ctx, dsn)
			require.NoError(godog.T(ctx), err)
			broken.Close()
			a = New(broken, baseURL, a.limits, nil)
			post(validBody)
		default:
			godog.T(ctx).Fatal(failure)
		}
	})
	s.Step(`^recebo (\d+) em "(.*)" com o texto "(.*)"$`, func(ctx context.Context, status int, language, msg string) {
		t := require.New(godog.T(ctx))
		t.Equal(status, w.Code)
		t.Equal(language, w.Header().Get("Content-Language"))
		t.Contains(w.Header().Values("Vary"), "Accept-Language")
		t.Equal(msg, strings.TrimSpace(w.Body.String()))
	})
}
