package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/cucumber/godog"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func listSteps(s *godog.ScenarioContext, pool *pgxpool.Pool) {
	var a *App
	var mine, other *http.Cookie
	var created []string
	var foreign string
	var w *httptest.ResponseRecorder
	var page struct {
		Links []Link `json:"links"`
		More  bool   `json:"has_more"`
	}
	send := func(method, target, body string, cookie *http.Cookie) {
		r := httptest.NewRequest(method, target, strings.NewReader(body))
		r.RemoteAddr = "203.0.113.50:1"
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w = httptest.NewRecorder()
		a.ServeHTTP(w, r)
	}
	s.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		a = New(pool, baseURL, [3]int{1000, 1000, 1000}, nil)
		mine, other = signIn(godog.T(ctx), pool), signIn(godog.T(ctx), pool)
		created, foreign = nil, ""
		return ctx, nil
	})
	s.Step(`^que criei (\d+) links e outra conta criou (\d+)$`, func(ctx context.Context, own, others int) {
		create := func(cookie *http.Cookie, n int) string {
			send("POST", collection, fmt.Sprintf(`{"url":"https://example.org/%d"}`, n), cookie)
			require.Equal(godog.T(ctx), 201, w.Code)
			var l Link
			require.NoError(godog.T(ctx), json.Unmarshal(w.Body.Bytes(), &l))
			return l.Code
		}
		// Limpa a cota entre execuções para o cenário medir apenas a lista.
		_, err := pool.Exec(ctx, "DELETE FROM rate_limits")
		require.NoError(godog.T(ctx), err)
		for i := range own {
			created = append(created, create(mine, i))
		}
		for i := range others {
			foreign = create(other, i)
		}
	})
	list := func(ctx context.Context, target string) {
		send("GET", target, "", mine)
		require.Equal(godog.T(ctx), 200, w.Code)
		require.NoError(godog.T(ctx), json.Unmarshal(w.Body.Bytes(), &page))
	}
	s.Step("^listo os meus links$", func(ctx context.Context) { list(ctx, collection) })
	s.Step(`^listo a página (\d+)$`, func(ctx context.Context, n int) { list(ctx, fmt.Sprintf("%s?page=%d", collection, n)) })
	s.Step("^recebo os meus 2 links, o mais novo primeiro$", func(ctx context.Context) {
		require.Len(godog.T(ctx), page.Links, 2)
		require.Equal(godog.T(ctx), []string{created[1], created[0]}, []string{page.Links[0].Code, page.Links[1].Code})
		require.Equal(godog.T(ctx), baseURL+"/"+created[1], page.Links[0].Short)
	})
	s.Step("^a lista vem vazia$", func(ctx context.Context) {
		require.JSONEq(godog.T(ctx), `{"links":[],"has_more":false}`, w.Body.String())
	})
	s.Step(`^recebo (\d+) links e há mais é "(sim|não)"$`, func(ctx context.Context, n int, more string) {
		require.Len(godog.T(ctx), page.Links, n)
		require.Equal(godog.T(ctx), more == "sim", page.More)
	})
	s.Step("^tento (consultar|invalidar) o link da outra conta$", func(operation string) {
		method := "GET"
		if operation == "invalidar" {
			method = "DELETE"
		}
		send(method, collection+"/"+foreign, "", mine)
	})
	s.Step(`^a resposta da lista é (\d+)$`, func(ctx context.Context, status int) { require.Equal(godog.T(ctx), status, w.Code) })
	s.Step("^o link da outra conta continua ativo$", func(ctx context.Context) {
		send("GET", "/"+foreign, "", nil)
		require.Equal(godog.T(ctx), 302, w.Code)
	})
	s.Step("^listo os links sem sessão$", func() { send("GET", collection, "", nil) })
}
