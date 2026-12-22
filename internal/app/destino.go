package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const tamanhoLote = 500

var falhaConsulta = errors.New("falha na consulta de destinos")

type consultaDestino struct {
	endereco string
	cliente  http.Client
}

func (a *App) configurarConsulta(chave, endereco string) {
	if strings.TrimSpace(chave) == "" {
		slog.Warn("Checagem de destinos desativada por falta de chave")
		return
	}
	a.consulta = &consultaDestino{
		endereco: endereco + "?key=" + url.QueryEscape(chave),
		cliente:  http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}
}

// IniciarChecagem configura a criação antes de servir pedidos e agenda revisões.
func (a *App) IniciarChecagem(ctx context.Context, chave string) {
	a.configurarConsulta(chave, "https://safebrowsing.googleapis.com/v4/threatMatches:find")
	if a.consulta == nil {
		return
	}
	go func() {
		relogio := time.NewTicker(time.Hour)
		defer relogio.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-relogio.C:
				if a.revisar(ctx) != nil && ctx.Err() == nil {
					slog.Warn("Falha na revisão de destinos")
				}
			}
		}
	}()
}

type entrada struct {
	URL string `json:"url"`
}

func (c *consultaDestino) verificar(ctx context.Context, destinos []string) (map[string]bool, error) {
	entradas := make([]entrada, len(destinos))
	listados := make(map[string]bool, len(destinos))
	for i, d := range destinos {
		entradas[i] = entrada{d}
		listados[d] = false
	}
	corpo, err := json.Marshal(map[string]any{
		"client": map[string]string{"clientId": "shorturl", "clientVersion": "1.0"},
		"threatInfo": map[string]any{
			"threatTypes":      []string{"SOCIAL_ENGINEERING", "MALWARE"},
			"platformTypes":    []string{"ANY_PLATFORM"},
			"threatEntryTypes": []string{"URL"},
			"threatEntries":    entradas,
		},
	})
	if err != nil {
		return nil, falhaConsulta
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endereco, bytes.NewReader(corpo))
	if err != nil {
		return nil, falhaConsulta
	}
	req.Header.Set("Content-Type", "application/json")
	// Erros HTTP podem incluir a chave. Nunca propague a mensagem original.
	resp, err := c.cliente.Do(req)
	if err != nil {
		return nil, falhaConsulta
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, falhaConsulta
	}
	const limite = 8 << 20
	dados, err := io.ReadAll(io.LimitReader(resp.Body, limite+1))
	var objeto map[string]json.RawMessage
	if err != nil || len(dados) > limite || json.Unmarshal(dados, &objeto) != nil || objeto == nil {
		return nil, falhaConsulta
	}
	if len(objeto) == 0 {
		return listados, nil
	}
	var resultados []struct {
		Threat entrada `json:"threat"`
	}
	if json.Unmarshal(objeto["matches"], &resultados) != nil || resultados == nil {
		return nil, falhaConsulta
	}
	for _, item := range resultados {
		if _, ok := listados[item.Threat.URL]; !ok {
			return nil, falhaConsulta
		}
		listados[item.Threat.URL] = true
	}
	return listados, nil
}

// Libera a conexão antes de consultar o serviço externo.
func (a *App) revisar(ctx context.Context) error {
	type registro struct {
		ID  int64
		URL string
	}
	var ultimo int64
	for {
		linhas, err := a.db.Query(ctx, `SELECT id,original_url FROM urls
 WHERE id>$1 AND revoked_at IS NULL AND expires_at>now() ORDER BY id LIMIT $2`, ultimo, tamanhoLote)
		if err != nil {
			return err
		}
		lote, err := pgx.CollectRows(linhas, pgx.RowToStructByPos[registro])
		if err != nil || len(lote) == 0 {
			return err
		}
		destinos := make([]string, len(lote))
		for i, item := range lote {
			destinos[i] = item.URL
		}
		listados, err := a.consulta.verificar(ctx, destinos)
		if err != nil {
			return err
		}
		var ids []int64
		for _, item := range lote {
			if listados[item.URL] {
				ids = append(ids, item.ID)
			}
		}
		if len(ids) > 0 {
			alterados, err := a.db.Exec(ctx, `UPDATE urls SET revoked_at=now()
 WHERE id=ANY($1) AND revoked_at IS NULL AND expires_at>now()`, ids)
			if err != nil {
				return err
			}
			a.metrics.revoked.Add(float64(alterados.RowsAffected()))
		}
		if len(lote) < tamanhoLote {
			return nil
		}
		ultimo = lote[len(lote)-1].ID
	}
}
