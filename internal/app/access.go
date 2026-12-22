package app

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type subjectKey struct{}

// Sessões de contas bloqueadas não valem.
// Sessions of blocked accounts are not valid.
const sessionQuery = `SELECT subject,name,email FROM sessions s WHERE token_hash=$1 AND expires_at>now()
 AND NOT EXISTS(SELECT 1 FROM blocked_accounts b WHERE b.subject=s.subject)`

type account struct {
	Subject string `json:"-"`
	Name    string `json:"name"`
	Email   string `json:"email"`
}

// account devolve nil quando não há sessão válida.
// account returns nil without a valid session.
func (a *App) account(r *http.Request) (*account, error) {
	hash := sha256.Sum256([]byte(a.readCookie(r, "session")))
	var u account
	err := a.db.QueryRow(r.Context(), sessionQuery, hash[:]).Scan(&u.Subject, &u.Name, &u.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// private exige sessão e aplica a cota da conta, além da cota por rede.
// private requires a session and applies a per account quota on top of the
// network quota.
func (a *App) private(route string, i int, fn endpoint) endpoint {
	return func(w http.ResponseWriter, r *http.Request) (int, error) {
		// SameSite não barra subdomínios; a origem precisa ser a do serviço.
		if origin := r.Header.Get("Origin"); origin != "" && origin != a.Base {
			return 403, nil
		}
		u, err := a.account(r)
		if err != nil {
			return 503, err
		}
		if u == nil {
			return 401, nil
		}
		n, err := a.hit(r.Context(), "account "+route+" "+u.Subject)
		if err != nil {
			return 503, err
		}
		if n > a.limits[i] {
			a.metrics.blocked.Inc()
			return 429, nil
		}
		return fn(w, r.WithContext(context.WithValue(r.Context(), subjectKey{}, u.Subject)))
	}
}

var ErrNoOwner = errors.New("link sem conta")

// Block bloqueia a conta dona do código: encerra as sessões e invalida os links.
// Block blocks the account owning the code, ending sessions and disabling links.
func Block(ctx context.Context, p *pgxpool.Pool, code string) error {
	return pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error {
		var owner *string
		if err := tx.QueryRow(ctx, "SELECT owner_subject FROM urls WHERE code=$1", code).Scan(&owner); err != nil {
			return err
		}
		if owner == nil {
			return ErrNoOwner
		}
		for _, q := range []string{
			"INSERT INTO blocked_accounts(subject) VALUES($1) ON CONFLICT DO NOTHING",
			"DELETE FROM sessions WHERE subject=$1",
			"UPDATE urls SET revoked_at=coalesce(revoked_at,now()) WHERE owner_subject=$1",
		} {
			if _, err := tx.Exec(ctx, q, *owner); err != nil {
				return err
			}
		}
		return nil
	})
}

// Serializa criação e exclusão por conta entre réplicas. A sessão pode
// ter sido encerrada enquanto a requisição aguardava a outra transação.
func (a *App) transacaoConta(r *http.Request, subject string) (pgx.Tx, error) {
	ctx := r.Context()
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", subject); err == nil {
		hash := sha256.Sum256([]byte(a.readCookie(r, "session")))
		var u account
		err = tx.QueryRow(ctx, sessionQuery, hash[:]).Scan(&u.Subject, &u.Name, &u.Email)
		if err == nil && u.Subject == subject {
			return tx, nil
		}
		if err == nil {
			err = pgx.ErrNoRows
		}
	}
	tx.Rollback(ctx)
	return nil, err
}

func (a *App) excluirConta(w http.ResponseWriter, r *http.Request) (int, error) {
	if r.Header.Get("Origin") != a.Base {
		return 403, nil
	}
	u, err := a.account(r)
	if err != nil {
		return 503, err
	}
	if u == nil {
		return 401, nil
	}
	ctx := r.Context()
	tx, err := a.transacaoConta(r, u.Subject)
	if errors.Is(err, pgx.ErrNoRows) {
		return 401, nil
	}
	if err != nil {
		return 503, err
	}
	defer tx.Rollback(ctx)
	// A coluna de destino é obrigatória. O código continua sob a restrição UNIQUE.
	if _, err = tx.Exec(ctx, `UPDATE urls SET original_url='',owner_subject=NULL,
 revoked_at=coalesce(revoked_at,now()) WHERE owner_subject=$1`, u.Subject); err != nil {
		return 503, err
	}
	if _, err = tx.Exec(ctx, "DELETE FROM sessions WHERE subject=$1", u.Subject); err != nil {
		return 503, err
	}
	criar := sha256.Sum256([]byte("account create " + u.Subject))
	gerenciar := sha256.Sum256([]byte("account manage " + u.Subject))
	if _, err = tx.Exec(ctx, "DELETE FROM rate_limits WHERE id IN ($1,$2)", criar[:], gerenciar[:]); err != nil {
		return 503, err
	}
	if err = tx.Commit(ctx); err != nil {
		return 503, err
	}
	http.SetCookie(w, a.cookie("session", "", 0))
	w.WriteHeader(http.StatusNoContent)
	return 204, nil
}
