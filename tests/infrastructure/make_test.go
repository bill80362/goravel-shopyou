package infrastructure

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMakeTargets(t *testing.T) {
	t.Parallel()

	contents, err := os.ReadFile("../../Makefile")
	require.NoError(t, err, "Makefile must exist")
	makefile := string(contents)

	targets := []string{
		"up",
		"down",
		"restart",
		"logs",
		"migrate",
		"seed",
		"test",
		"lint",
		"fmt",
		"shell",
		"reset",
	}
	for _, target := range targets {
		require.Regexp(t, `(?m)^`+target+`:`, makefile)
	}

	require.Contains(t, makefile, "docker compose")
	require.Contains(t, makefile, "gofmt")
	require.Contains(t, makefile, "golangci-lint:v2.16.0")
	require.Contains(t, makefile, "CONFIRM_RESET=reset-all-data")
	require.Contains(t, targetRecipe(makefile, "up"), "/health")
	require.Contains(t, targetRecipe(makefile, "up"), "200 OK")
	require.Contains(t, targetRecipe(makefile, "test"), "DB_CONNECTION=mariadb_test")

	destructive := []string{"down -v", "--volumes", "rm -f -v"}
	for _, target := range targets {
		recipe := targetRecipe(makefile, target)
		for _, command := range destructive {
			if target != "reset" {
				require.NotContains(t, recipe, command, "%s must not be destructive", target)
			}
		}
	}
	require.Contains(t, targetRecipe(makefile, "reset"), "down -v")
}

func targetRecipe(makefile string, target string) string {
	lines := strings.Split(makefile, "\n")
	var recipe []string
	inTarget := false
	for _, line := range lines {
		if !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			inTarget = strings.HasPrefix(line, target+":")
			continue
		}
		if inTarget {
			recipe = append(recipe, line)
		}
	}

	return strings.Join(recipe, "\n")
}
