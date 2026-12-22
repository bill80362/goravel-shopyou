package infrastructure

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestToolchainPins(t *testing.T) {
	t.Parallel()

	lintConfig, err := os.ReadFile("../../.golangci.yml")
	require.NoError(t, err)
	require.Contains(t, string(lintConfig), `version: "2"`)
	require.Contains(t, string(lintConfig), "golangci-lint v2.16.0")

	dockerfile, err := os.ReadFile("../../Dockerfile")
	require.NoError(t, err)
	require.Contains(t, string(dockerfile), "FROM golang:1.26.12 AS build")

	makefile, err := os.ReadFile("../../Makefile")
	require.NoError(t, err)
	require.Contains(t, string(makefile), "golangci-lint:v2.16.0")
	require.Contains(t, string(makefile), "gofmt")

	workflow, err := os.ReadFile("../../.github/workflows/ci.yml")
	require.NoError(t, err)
	ci := string(workflow)
	require.Contains(t, ci, `GO_VERSION: "1.26.12"`)
	require.Contains(t, ci, `GOLANGCI_LINT_VERSION: "v2.16.0"`)
	require.Contains(t, ci, "make fmt")
	require.Contains(t, ci, "make test")
	require.Contains(t, ci, "make lint")
	require.NotContains(t, ci, "deploy")
	require.NotContains(t, ci, "cloud run")
}
