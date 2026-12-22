package app

import (
	"net/http"

	"golang.org/x/text/language"
)

var messages = map[int]struct{ pt, en string }{
	400: {"URL ou validade inválida.", "Invalid URL or expiration date."},
	401: {"Entre para continuar.", "Sign in to continue."},
	403: {"Chave de gestão inválida.", "Invalid management key."},
	404: {"Link não encontrado.", "Link not found."},
	410: {"Link expirado ou invalidado.", "Link expired or disabled."},
	429: {"Limite atingido. Tente no próximo minuto.", "Rate limit reached. Try again in a minute."},
	503: {"Serviço indisponível.", "Service unavailable."},
}

func writeError(w http.ResponseWriter, r *http.Request, status int) {
	lang := "pt-BR"
	msg := messages[status].pt
	tags, _, _ := language.ParseAcceptLanguage(r.Header.Get("Accept-Language"))
	for _, tag := range tags {
		base, _ := tag.Base()
		if base.String() == "pt" {
			break
		}
		if base.String() == "en" {
			lang = "en"
			msg = messages[status].en
			break
		}
	}
	w.Header().Set("Content-Language", lang)
	w.Header().Add("Vary", "Accept-Language")
	http.Error(w, msg, status)
}
