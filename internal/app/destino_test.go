package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/cucumber/godog"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func passosDestino(s *godog.ScenarioContext, banco *pgxpool.Pool) {
	var a *App
	var sessao *http.Cookie
	var resposta *httptest.ResponseRecorder
	var destino, codigo, resultado string
	var consultas atomic.Int32
	var fechar func()
	s.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if fechar != nil {
			fechar()
		}
		return ctx, nil
	})
	preparar := func(ctx context.Context, estado string) {
		t := godog.T(ctx)
		a = New(banco, baseURL, [3]int{100, 100, 5000}, nil)
		sessao = signIn(t, banco)
		destino = publicURL + random(12)
		resultado = estado
		falso := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			consultas.Add(1)
			var dados struct {
				ThreatInfo struct {
					ThreatEntries    []struct{ URL string }
					ThreatTypes      []string
					PlatformTypes    []string
					ThreatEntryTypes []string
				}
			}
			if r.Method != "POST" || r.URL.Query().Get("key") == "" || json.NewDecoder(r.Body).Decode(&dados) != nil ||
				!slices.Contains(dados.ThreatInfo.ThreatTypes, "MALWARE") ||
				!slices.Contains(dados.ThreatInfo.ThreatTypes, "SOCIAL_ENGINEERING") ||
				!slices.Contains(dados.ThreatInfo.PlatformTypes, "ANY_PLATFORM") ||
				!slices.Contains(dados.ThreatInfo.ThreatEntryTypes, "URL") ||
				len(dados.ThreatInfo.ThreatEntries) > 500 {
				w.WriteHeader(400)
				return
			}
			for _, item := range dados.ThreatInfo.ThreatEntries {
				if item.URL != destino {
					continue
				}
				switch estado {
				case "indisponível":
					w.WriteHeader(500)
					return
				case "inválido":
					fmt.Fprint(w, "null")
					return
				case "phishing", "malware":
					tipo := "MALWARE"
					if estado == "phishing" {
						tipo = "SOCIAL_ENGINEERING"
					}
					fmt.Fprintf(w, `{"matches":[{"threatType":%q,"threat":{"url":%q}}]}`, tipo, destino)
					return
				}
			}
			fmt.Fprint(w, "{}")
		}))
		fechar = falso.Close
		chave := random(20)
		if estado == "sem chave" {
			chave = ""
		}
		a.configurarConsulta(chave, falso.URL)
	}
	criar := func(idioma string) {
		r := httptest.NewRequest("POST", collection, strings.NewReader(fmt.Sprintf(`{"url":%q}`, destino)))
		r.Header.Set("Accept-Language", idioma)
		r.Header.Set("Content-Type", "application/json")
		r.AddCookie(sessao)
		resposta = httptest.NewRecorder()
		a.ServeHTTP(resposta, r)
	}
	s.Step(`^que entrei e a verificação indica "(.*)"$`, preparar)
	s.Step(`^tento encurtar no idioma "(.*)"$`, criar)
	s.Step(`^a criação responde (\d+) com "(.*)" e só salva em caso de sucesso$`, func(ctx context.Context, status int, msg string) {
		t := godog.T(ctx)
		require.Equal(t, status, resposta.Code)
		if status != 201 {
			require.Equal(t, msg, strings.TrimSpace(resposta.Body.String()))
		}
		if resultado == "sem chave" {
			require.Zero(t, consultas.Load())
		} else {
			require.Equal(t, int32(1), consultas.Load())
		}
		var salvo bool
		require.NoError(t, banco.QueryRow(ctx, "SELECT EXISTS(SELECT FROM urls WHERE original_url=$1)", destino).Scan(&salvo))
		require.Equal(t, status == 201, salvo)
	})
	s.Step(`^que tenho um link ativo que passou a ter resultado "(.*)"$`, func(ctx context.Context, estado string) {
		preparar(ctx, estado)
		anterior := a
		a = New(banco, baseURL, [3]int{100, 100, 5000}, nil)
		criar("pt-BR")
		a = anterior
		var link Link
		require.Equal(godog.T(ctx), 201, resposta.Code)
		require.NoError(godog.T(ctx), json.Unmarshal(resposta.Body.Bytes(), &link))
		codigo = link.Code
	})
	s.Step(`^ocorre a revisão periódica$`, func(ctx context.Context) {
		err := a.revisar(ctx)
		if resultado == "indisponível" {
			require.Error(godog.T(ctx), err)
		} else {
			require.NoError(godog.T(ctx), err)
		}
	})
	s.Step(`^o link responde (\d+) sem nova consulta$`, func(ctx context.Context, status int) {
		n := consultas.Load()
		w := httptest.NewRecorder()
		a.ServeHTTP(w, httptest.NewRequest("GET", "/"+codigo, nil))
		require.Equal(godog.T(ctx), status, w.Code)
		require.Positive(godog.T(ctx), n)
		require.Equal(godog.T(ctx), n, consultas.Load())
	})
}

func TestFalhaConsulta(t *testing.T) {
	for _, corpo := range []string{"", "{}", `{"matches":null}`, `{"matches":[{}]}`, `{"error":{}}`, `{}{}`} {
		t.Run(corpo, func(t *testing.T) {
			falso := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, corpo)
			}))
			defer falso.Close()
			a := new(App)
			a.configurarConsulta(random(16), falso.URL)
			ctx, cancelar := context.WithCancel(t.Context())
			defer cancelar()
			if corpo == "{}" {
				cancelar()
			}
			_, err := a.consulta.verificar(ctx, []string{publicURL})
			require.ErrorIs(t, err, falhaConsulta)
		})
	}
}
