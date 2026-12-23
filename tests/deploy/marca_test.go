package deploy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/cucumber/godog"
)

// zitadelFalso reproduz o que o playbook usa da API: rascunho e marca ativa,
// envio de imagens, textos por idioma e a recusa de atualização sem mudança.
type zitadelFalso struct {
	mu            sync.Mutex
	url           string
	draft, active map[string]any
	assets        map[string][]byte
	texts         map[string]map[string]any
	writes        []string
}

func padrao() map[string]any {
	return map[string]any{"isDefault": true, "primaryColor": "#5469d4", "themeMode": "THEME_MODE_AUTO"}
}

func novoZitadel() (*zitadelFalso, *httptest.Server) {
	z := &zitadelFalso{draft: padrao(), active: padrao(), assets: map[string][]byte{}, texts: map[string]map[string]any{}}
	s := httptest.NewServer(z)
	z.url = s.URL
	return z, s
}

func (z *zitadelFalso) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	z.mu.Lock()
	defer z.mu.Unlock()
	reply := func(code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}
	if data, ok := z.assets[r.URL.Path]; ok && r.Method == http.MethodGet {
		_, _ = w.Write(data)
		return
	}
	if r.Header.Get("Authorization") != "Bearer token-de-teste" {
		reply(401, map[string]any{"message": "unauthenticated"})
		return
	}
	body := map[string]any{}
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		_ = json.NewDecoder(r.Body).Decode(&body)
	}
	if r.URL.Path == "/v2/organizations/_search" {
		result := []any{}
		if raw, _ := json.Marshal(body); strings.Contains(string(raw), `"name":"12e.link"`) {
			result = append(result, map[string]any{"id": "1", "name": "12e.link"})
		}
		reply(200, map[string]any{"result": result})
		return
	}
	switch key := r.Method + " " + r.URL.Path; {
	case key == "GET /management/v1/policies/label/_preview":
		reply(200, map[string]any{"policy": z.draft})
	case key == "GET /management/v1/policies/label":
		reply(200, map[string]any{"policy": z.active})
	case key == "POST /management/v1/policies/label" || key == "PUT /management/v1/policies/label":
		same := !z.isDefault()
		for k, v := range body {
			same = same && fmt.Sprint(z.draft[k]) == fmt.Sprint(v)
		}
		if same {
			reply(400, map[string]any{"message": "Private Label Policy has not been changed"})
			return
		}
		z.writes = append(z.writes, key)
		delete(z.draft, "isDefault")
		maps.Copy(z.draft, body)
		reply(200, map[string]any{})
	case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/assets/v1/org/policy/label/"):
		f, _, err := r.FormFile("file")
		if err != nil || z.isDefault() {
			reply(400, map[string]any{"message": "envio inválido"})
			return
		}
		data, _ := io.ReadAll(f)
		kind := strings.TrimPrefix(r.URL.Path, "/assets/v1/org/policy/label/")
		field := map[string]string{"logo": "logoUrl", "logo/dark": "logoUrlDark", "icon": "iconUrl", "icon/dark": "iconUrlDark"}[kind]
		path := fmt.Sprintf("/assets/v1/1/%s-%d", field, len(z.writes))
		z.assets[path], z.draft[field] = data, z.url+path
		z.writes = append(z.writes, key)
		reply(200, map[string]any{})
	case key == "POST /management/v1/policies/label/_activate":
		z.active = maps.Clone(z.draft)
		z.writes = append(z.writes, key)
		reply(200, map[string]any{})
	case key == "GET /v2/settings/hosted_login_translation":
		t := z.texts[r.URL.Query().Get("locale")]
		if t == nil {
			t = map[string]any{}
		}
		reply(200, map[string]any{"translations": t})
	case key == "PUT /v2/settings/hosted_login_translation":
		t, _ := body["translations"].(map[string]any)
		z.texts[fmt.Sprint(body["locale"])] = t
		z.writes = append(z.writes, key)
		reply(200, map[string]any{})
	default:
		reply(404, map[string]any{"message": key})
	}
}

func (z *zitadelFalso) isDefault() bool { return z.draft["isDefault"] == true }

func marcaSteps(s *godog.ScenarioContext) {
	var z *zitadelFalso
	var server *httptest.Server
	var output string
	var runErr error
	run := func(condition string, extra ...string) {
		url, org, token := server.URL, "12e.link", "token-de-teste"
		switch condition {
		case "sem token":
			token = ""
		case "sem o endereço do provedor":
			url = ""
		case "com organização inexistente":
			org = "outra"
		}
		args := append([]string{"../../deploy/ansible/login-marca.yml", "-e", "zitadel_url=" + url, "-e", "zitadel_org_name=" + org}, extra...)
		cmd := exec.Command("ansible-playbook", args...)
		cmd.Env = append(os.Environ(), "ZITADEL_TOKEN="+token, "ZITADEL_URL=", "ANSIBLE_NOCOLOR=1", "ANSIBLE_LOCALHOST_WARNING=False", "ANSIBLE_INVENTORY_UNPARSED_WARNING=False")
		var buf bytes.Buffer
		cmd.Stdout, cmd.Stderr = &buf, &buf
		runErr = cmd.Run()
		output = buf.String()
	}
	succeeded := func() error {
		if runErr != nil {
			return fmt.Errorf("playbook falhou: %v\n%s", runErr, output)
		}
		if strings.Contains(output, "token-de-teste") {
			return fmt.Errorf("o token apareceu na saída")
		}
		return nil
	}
	s.Step("^uma organização sem marca própria$", func() { z, server = novoZitadel() })
	s.Step("^uma organização que já recebeu a marca$", func() error {
		z, server = novoZitadel()
		run("")
		z.writes = nil
		return succeeded()
	})
	s.Step("^uma organização com um texto próprio em outra tela$", func() {
		z, server = novoZitadel()
		z.texts["pt"] = map[string]any{"password": map[string]any{"title": "Meu texto"}}
	})
	s.Step("^executo o playbook da marca$", func() { run("") })
	s.Step("^executo o playbook da marca em modo de simulação$", func() { run("", "--check") })
	s.Step("^executo o playbook da marca (sem token|sem o endereço do provedor|com organização inexistente)$", func(c string) { run(c) })
	s.Step("^a tela de login fica com as cores, os logos e os textos do ShortURL$", func() error {
		if err := succeeded(); err != nil {
			return err
		}
		if z.active["primaryColor"] != "#007267" || z.active["backgroundColorDark"] != "#081c20" || z.active["disableWatermark"] != true {
			return fmt.Errorf("cores não aplicadas: %v", z.active)
		}
		for _, field := range []string{"logoUrl", "logoUrlDark", "iconUrl", "iconUrlDark"} {
			if z.active[field] == nil {
				return fmt.Errorf("falta %s", field)
			}
		}
		for _, locale := range []string{"pt", "en"} {
			if !strings.Contains(fmt.Sprint(z.texts[locale]), "12e.link") {
				return fmt.Errorf("falta o texto em %s", locale)
			}
		}
		return nil
	})
	s.Step("^nada é gravado no provedor$", func() error {
		if len(z.writes) > 0 {
			return fmt.Errorf("gravações inesperadas: %v\n%s", z.writes, output)
		}
		return nil
	})
	s.Step("^as pendências são informadas$", func() error {
		if err := succeeded(); err != nil {
			return err
		}
		for _, item := range []string{"cores", "logo", "textos pt", "textos en"} {
			if !strings.Contains(output, item) {
				return fmt.Errorf("faltou informar %q:\n%s", item, output)
			}
		}
		return nil
	})
	s.Step("^o texto próprio continua lá$", func() error {
		if err := succeeded(); err != nil {
			return err
		}
		if !strings.Contains(fmt.Sprint(z.texts["pt"]), "Meu texto") {
			return fmt.Errorf("texto perdido: %v", z.texts["pt"])
		}
		return nil
	})
	s.Step(`^a execução falha informando "([^"]*)"$`, func(message string) error {
		if runErr == nil || !strings.Contains(output, message) {
			return fmt.Errorf("esperava falha com %q: err=%v\n%s", message, runErr, output)
		}
		return nil
	})
}
