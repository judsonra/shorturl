package app

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/cucumber/godog"
	"github.com/stretchr/testify/require"
)

func buildCLI(t *testing.T) string {
	dir := t.TempDir()
	binary := filepath.Join(dir, "shorturl")
	// A CLI não serve páginas nesses testes. Permita também uma árvore sem build do frontend.
	asset, err := filepath.Abs("../../web/dist/index.html")
	require.NoError(t, err)
	stub := filepath.Join(dir, "index.html")
	require.NoError(t, os.WriteFile(stub, []byte("test"), 0600))
	overlay := filepath.Join(dir, "overlay.json")
	data, err := json.Marshal(map[string]any{"Replace": map[string]string{asset: stub}})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(overlay, data, 0600))
	out, err := exec.Command("go", "build", "-buildvcs=false", "-overlay", overlay, "-o", binary, "../../cmd/shorturl").CombinedOutput()
	require.NoError(t, err, "%s", out)
	return binary
}

func cliSteps(s *godog.ScenarioContext, binary, dsn string, path *string) {
	var output []byte
	var result error
	run := func(ctx context.Context, env []string, args ...string) {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, binary, args...)
		cmd.Env = env
		output, result = cmd.CombinedOutput()
	}
	s.Step("^executo revoke para esse código$", func(ctx context.Context) {
		run(ctx, []string{"DATABASE_URL=" + dsn}, "revoke", (*path)[1:])
		require.NoError(godog.T(ctx), result, "%s", output)
	})
	s.Step("^executo a CLI com (.*)$", func(ctx context.Context, problem string) {
		env := []string{"DATABASE_URL=" + dsn, "PUBLIC_BASE_URL=https://short.test"}
		switch problem {
		case "comando desconhecido":
			run(ctx, env, "unknown")
		case "DATABASE_URL ausente":
			run(ctx, env[1:], "serve")
		case "PUBLIC_BASE_URL inválida":
			run(ctx, []string{env[0], "PUBLIC_BASE_URL=https://short.test/path"}, "serve")
		default:
			godog.T(ctx).Fatal(problem)
		}
	})
	s.Step(`^o processo termina com código 1 e informa "([^"]+)"$`, func(ctx context.Context, msg string) {
		t := godog.T(ctx)
		var exit *exec.ExitError
		require.ErrorAs(t, result, &exit)
		require.Equal(t, 1, exit.ExitCode())
		require.Contains(t, string(output), msg)
	})
}
