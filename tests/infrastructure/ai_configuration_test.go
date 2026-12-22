package infrastructure

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAIConfiguration(t *testing.T) {
	t.Parallel()

	agents := readProjectFile(t, "../../AGENTS.md")
	require.Contains(t, agents, "README.md")
	require.Contains(t, agents, "openspec")
	require.Contains(t, agents, "make test")
	require.Contains(t, agents, "Goravel v1.18.1")
	require.Contains(t, agents, "MariaDB 11.4")

	copilot := readProjectFile(t, "../../.github/muse-instructions.md")
	require.Contains(t, copilot, "AGENTS.md")

	for _, path := range []string{
		"../../.github/instructions/go.instructions.md",
		"../../.github/instructions/migrations.instructions.md",
		"../../.github/instructions/templates.instructions.md",
		"../../.github/instructions/openspec.instructions.md",
		"../../.github/skills/goravel-development/SKILL.md",
		"../../openspec/specs/.gitkeep",
	} {
		_, err := os.Stat(path)
		require.NoError(t, err, "%s must exist", path)
	}

	settings := readProjectFile(t, "../../.vscode/settings.json")
	var settingsJSON map[string]any
	require.NoError(t, json.Unmarshal([]byte(settings), &settingsJSON))
	require.Equal(t, true, settingsJSON["chat.useAgentsMdFile"])

	mcp := readProjectFile(t, "../../.vscode/mcp.json")
	require.Contains(t, mcp, "${env:")
	require.Contains(t, strings.ToLower(mcp), "readonly")
	for _, forbidden := range []string{"ghp_", "github_pat_", "sk-", "BEGIN " + "OPENSSH", "BEGIN " + "RSA"} {
		require.NotContains(t, mcp, forbidden)
	}
}

func readProjectFile(t *testing.T, path string) string {
	t.Helper()
	contents, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(contents)
}
