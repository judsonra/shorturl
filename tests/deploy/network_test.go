package deploy

import (
	"encoding/json"
	"fmt"
	"github.com/cucumber/godog"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

type service struct {
	ReadOnly    bool     `json:"read_only"`
	CapDrop     []string `json:"cap_drop"`
	Security    []string `json:"security_opt"`
	Healthcheck struct {
		Test              []string
		Interval, Timeout string
		Retries           int
		Disable           bool
	}
	Volumes []struct{ Type, Source, Target string }
	Tmpfs   []string
	Ports   []struct {
		HostIP string `json:"host_ip"`
	}
	Environment map[string]string
	Networks    map[string]any
}

func TestDeployment(t *testing.T) {
	var cfg struct {
		Services map[string]service
		Networks map[string]struct{ External bool }
	}
	parse := func(file string) error {
		data, e := exec.Command("docker", "compose", "--profile", "migration", "--env-file", "../../.env.example", "-f", "../../"+file, "config", "--format", "json").Output()
		if e != nil {
			return e
		}
		cfg.Services = nil
		cfg.Networks = nil
		return json.Unmarshal(data, &cfg)
	}
	suite := godog.TestSuite{Options: &godog.Options{Format: "progress", Paths: []string{"../../features/deploy"}, TestingT: t, Strict: true}, ScenarioInitializer: func(s *godog.ScenarioContext) {
		marcaSteps(s)
		s.Step("^as réplicas usam raiz somente leitura, descartam todas as capacidades e proíbem novos privilégios$", func() error {
			v := cfg.Services["shorturl"]
			if !v.ReadOnly || !slices.Contains(v.CapDrop, "ALL") || !slices.Contains(v.Security, "no-new-privileges:true") {
				return fmt.Errorf("read_only=%t cap_drop=%v security_opt=%v", v.ReadOnly, v.CapDrop, v.Security)
			}
			return nil
		})
		s.Step("^o Compose executa o healthcheck da aplicação a cada 30 segundos$", func() error {
			h := cfg.Services["shorturl"].Healthcheck
			if h.Disable || !slices.Equal(h.Test, []string{"CMD", "/app/shorturl", "healthcheck"}) || h.Interval != "30s" || h.Timeout != "5s" || h.Retries != 3 {
				return fmt.Errorf("healthcheck inesperado: %+v", h)
			}
			return nil
		})
		s.Step("^valido o Compose com as variáveis de exemplo$", func() error { return parse("compose.yaml") })
		s.Step("^valido o Compose de desenvolvimento$", func() error { return parse("compose.dev.yaml") })
		s.Step("^a aplicação usa apenas a rede de infraestrutura sem publicar portas$", func() error {
			if len(cfg.Services) != 2 || !cfg.Networks["infraestrutura"].External {
				return fmt.Errorf("rede ou serviços inesperados")
			}
			for _, v := range cfg.Services {
				if len(v.Ports) > 0 || len(v.Networks) != 1 {
					return fmt.Errorf("exposição indevida")
				}
			}
			return nil
		})
		s.Step("^o pool usa o limite configurado$", func() error {
			if cfg.Services["shorturl"].Environment["DB_MAX_CONNECTIONS"] != "10" {
				return fmt.Errorf("limite do pool inválido")
			}
			return nil
		})
		s.Step("^as credenciais de migração ficam separadas$", func() error {
			app, mig := cfg.Services["shorturl"].Environment, cfg.Services["migrate"].Environment
			if !strings.Contains(app["DATABASE_URL"], "shorturl_app:") || !strings.Contains(mig["DATABASE_URL"], "shorturl_migrator:") || app["MIGRATION_DATABASE_URL"] != "" {
				return fmt.Errorf("credenciais não separadas")
			}
			return nil
		})
		s.Step("^o diretório de dados do PostgreSQL usa um volume nomeado$", func() error {
			db := cfg.Services["postgres"]
			for _, v := range db.Volumes {
				if v.Target == "/var/lib/postgresql/data" && v.Type == "volume" && v.Source != "" && len(db.Tmpfs) == 0 {
					return nil
				}
			}
			return fmt.Errorf("volume persistente ausente")
		})
		s.Step("^a única porta publicada usa loopback$", func() error {
			n := 0
			for _, v := range cfg.Services {
				for _, p := range v.Ports {
					n++
					if p.HostIP != "127.0.0.1" {
						return fmt.Errorf("sem loopback")
					}
				}
			}
			if n != 1 {
				return fmt.Errorf("esperada uma porta")
			}
			return nil
		})
	}}
	if suite.Run() != 0 {
		t.Fail()
	}
}
