package app

import (
	"context"
	"crypto/sha256"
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

	deleteBatch := func(cond string, codes []string) {
		body, _ := json.Marshal(map[string][]string{"codes": codes})
		r := httptest.NewRequest("DELETE", collection, strings.NewReader(string(body)))
		if cond != "sem sessão" {
			r.AddCookie(mine)
		}
		if cond != "sem origem" {
			r.Header.Set("Origin", baseURL)
		}
		if cond == "de outra origem" {
			r.Header.Set("Origin", "https://example.org")
		}
		w = httptest.NewRecorder()
		a.ServeHTTP(w, r)
	}
	s.Step("^excluo meus links junto com um alheio e um inexistente$", func() {
		deleteBatch("", append(created, foreign, "AbCd1234"))
	})
	s.Step("^tento excluir links (.+)$", func(cond string) {
		codes := created
		switch cond {
		case "com lote vazio":
			codes = []string{}
		case "com 21 itens":
			for len(codes) < 21 {
				codes = append(codes, created[0])
			}
		case "com código ruim":
			codes = append(codes, "!")
		}
		deleteBatch(cond, codes)
	})
	s.Step("^meu link continua ativo$", func(ctx context.Context) {
		send("GET", "/"+created[0], "", nil)
		require.Equal(godog.T(ctx), 302, w.Code)
	})

	var blocked bool
	var subject string
	s.Step("^tenho uma segunda sessão e um link já invalidado$", func(ctx context.Context) {
		send("DELETE", collection+"/"+created[0], "", mine)
		require.Equal(godog.T(ctx), 204, w.Code)
		hash := sha256.Sum256([]byte(mine.Value))
		res, err := pool.Exec(ctx, "INSERT INTO sessions SELECT $2,subject,email,name,expires_at FROM sessions WHERE token_hash=$1", hash[:], []byte(random(32)))
		require.NoError(godog.T(ctx), err)
		require.EqualValues(godog.T(ctx), 1, res.RowsAffected())
	})
	s.Step("^solicito a exclusão (da minha conta|sem sessão|sem origem|de outra origem|com conta bloqueada)$", func(ctx context.Context, cond string) {
		a.Auth = &Auth{}
		hash := sha256.Sum256([]byte(mine.Value))
		require.NoError(godog.T(ctx), pool.QueryRow(ctx, "SELECT subject FROM sessions WHERE token_hash=$1", hash[:]).Scan(&subject))
		blocked = cond == "com conta bloqueada"
		if blocked {
			_, err := pool.Exec(ctx, "INSERT INTO blocked_accounts(subject) VALUES($1)", subject)
			require.NoError(godog.T(ctx), err)
		}
		r := httptest.NewRequest("DELETE", "/api/v1/me", nil)
		if cond != "sem sessão" {
			r.AddCookie(mine)
		}
		if cond != "sem origem" {
			r.Header.Set("Origin", baseURL)
		}
		if cond == "de outra origem" {
			r.Header.Set("Origin", "null")
		}
		w = httptest.NewRecorder()
		a.ServeHTTP(w, r)
	})
	s.Step(`^a exclusão retorna (\d+)$`, func(ctx context.Context, status int) {
		require.Equal(godog.T(ctx), status, w.Code)
		if status == 204 {
			cookies := w.Result().Cookies()
			require.Len(godog.T(ctx), cookies, 1)
			require.Equal(godog.T(ctx), mine.Name, cookies[0].Name)
			require.Negative(godog.T(ctx), cookies[0].MaxAge)
		}
	})
	s.Step("^todos os meus códigos ficam reservados sem destino e retornam 410$", func(ctx context.Context) {
		for _, code := range created {
			var erased bool
			require.NoError(godog.T(ctx), pool.QueryRow(ctx, "SELECT original_url='' AND owner_subject IS NULL FROM urls WHERE code=$1", code).Scan(&erased))
			require.True(godog.T(ctx), erased)
			for _, method := range []string{"GET", "HEAD"} {
				send(method, "/"+code, "", nil)
				require.Equal(godog.T(ctx), 410, w.Code)
				require.Empty(godog.T(ctx), w.Header().Get("Location"))
			}
		}
	})
	s.Step("^nenhuma das minhas sessões continua válida$", func(ctx context.Context) {
		var count int
		require.NoError(godog.T(ctx), pool.QueryRow(ctx, "SELECT count(*) FROM sessions WHERE subject=$1", subject).Scan(&count))
		require.Zero(godog.T(ctx), count)
		for _, rota := range []string{"create", "manage"} {
			chave := sha256.Sum256([]byte("account " + rota + " " + subject))
			require.NoError(godog.T(ctx), pool.QueryRow(ctx, "SELECT count(*) FROM rate_limits WHERE id=$1", chave[:]).Scan(&count))
			require.Zero(godog.T(ctx), count)
		}
		send("GET", "/api/v1/me", "", mine)
		require.Equal(godog.T(ctx), 401, w.Code)
	})
	s.Step("^os dados e o bloqueio original são preservados$", func(ctx context.Context) {
		var kept, stillBlocked bool
		require.NoError(godog.T(ctx), pool.QueryRow(ctx, "SELECT original_url<>'' AND owner_subject=$1, EXISTS(SELECT FROM blocked_accounts WHERE subject=$1) FROM urls WHERE code=$2", subject, created[0]).Scan(&kept, &stillBlocked))
		require.True(godog.T(ctx), kept)
		require.Equal(godog.T(ctx), blocked, stillBlocked)
	})
}
