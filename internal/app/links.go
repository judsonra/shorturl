package app

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
)

const pageSize = 20

// list devolve os links da conta, do mais novo para o mais antigo.
// list returns the account's links, newest first.
func (a *App) list(w http.ResponseWriter, r *http.Request) (int, error) {
	page := 1
	if v := r.URL.Query().Get("page"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 100000 {
			return 400, nil
		}
		page = n
	}
	rows, err := a.db.Query(r.Context(), `SELECT code,original_url,created_at,expires_at,last_accessed_at,click_count,`+statusColumn+`
 FROM urls WHERE owner_subject=$1 ORDER BY id DESC LIMIT $2 OFFSET $3`, r.Context().Value(subjectKey{}), pageSize+1, (page-1)*pageSize)
	if err != nil {
		return 503, err
	}
	defer rows.Close()
	out := struct {
		Links []Link `json:"links"`
		More  bool   `json:"has_more"`
	}{Links: []Link{}}
	for rows.Next() {
		var l Link
		if err := rows.Scan(&l.Code, &l.URL, &l.Created, &l.Expires, &l.Last, &l.Count, &l.Status); err != nil {
			return 503, err
		}
		l.Short = a.Base + "/" + l.Code
		out.Links = append(out.Links, l)
	}
	if err := rows.Err(); err != nil {
		return 503, err
	}
	if len(out.Links) > pageSize {
		out.Links, out.More = out.Links[:pageSize], true
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
	return 200, nil
}

// deleteLinks mantém os códigos reservados, sem indicar quais pertenciam à conta.
func (a *App) deleteLinks(w http.ResponseWriter, r *http.Request) (int, error) {
	if r.Header.Get("Origin") != a.Base {
		return 403, nil
	}
	var in struct {
		Codes []string `json:"codes"`
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
	if err != nil || json.Unmarshal(raw, &in) != nil || len(in.Codes) == 0 || len(in.Codes) > pageSize {
		return 400, nil
	}
	for _, code := range in.Codes {
		if !codeRE.MatchString(code) {
			return 400, nil
		}
	}
	ctx := r.Context()
	_, err = a.db.Exec(ctx, `UPDATE urls SET original_url='', owner_subject=NULL,
 revoked_at=coalesce(revoked_at,now()) WHERE owner_subject=$1 AND code=ANY($2)`, ctx.Value(subjectKey{}), in.Codes)
	if err != nil {
		return 503, err
	}
	w.WriteHeader(http.StatusNoContent)
	return http.StatusNoContent, nil
}
