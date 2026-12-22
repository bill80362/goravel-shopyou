package infrastructure

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

type composeFile struct {
	Services map[string]composeService `yaml:"services"`
}

type composeService struct {
	Image       string                 `yaml:"image"`
	Build       composeBuild           `yaml:"build"`
	Command     []string               `yaml:"command"`
	DependsOn   map[string]dependsOn   `yaml:"depends_on"`
	Volumes     []string               `yaml:"volumes"`
	Environment map[string]interface{} `yaml:"environment"`
}

type composeBuild struct {
	Context    string `yaml:"context"`
	Dockerfile string `yaml:"dockerfile"`
	Target     string `yaml:"target"`
}

type dependsOn struct {
	Condition string `yaml:"condition"`
}

func TestComposeContract(t *testing.T) {
	t.Parallel()

	contents, err := os.ReadFile("../../compose.yaml")
	require.NoError(t, err, "compose.yaml must exist")

	var compose composeFile
	require.NoError(t, yaml.Unmarshal(contents, &compose))
	require.ElementsMatch(t, []string{"app", "mariadb", "mariadb-test"}, serviceNames(compose.Services))

	require.Equal(t, "mariadb:11.4", compose.Services["mariadb"].Image)
	require.Equal(t, "mariadb:11.4", compose.Services["mariadb-test"].Image)
	_, redisExists := compose.Services["redis"]
	require.False(t, redisExists, "Redis must not be part of the local foundation")

	app := compose.Services["app"]
	require.Equal(t, ".", app.Build.Context)
	require.Equal(t, "Dockerfile", app.Build.Dockerfile)
	require.Equal(t, "development", app.Build.Target)
	require.Equal(t, []string{"/out/shopyou"}, app.Command)
	require.Contains(t, app.DependsOn, "mariadb")
	require.Equal(t, "service_healthy", app.DependsOn["mariadb"].Condition)
	require.Contains(t, app.DependsOn, "mariadb-test")
	require.Equal(t, "service_healthy", app.DependsOn["mariadb-test"].Condition)
	require.True(t, containsVolume(app.Volumes, "./storage/app/public:/app/storage/app/public"), "app must mount local media storage")

	dockerfile, err := os.ReadFile("../../Dockerfile")
	require.NoError(t, err)
	require.Contains(t, string(dockerfile), "FROM golang:1.26.12 AS build")
}

func serviceNames(services map[string]composeService) []string {
	names := make([]string, 0, len(services))
	for name := range services {
		names = append(names, name)
	}
	return names
}

func containsVolume(volumes []string, expected string) bool {
	for _, volume := range volumes {
		if strings.TrimSpace(volume) == expected {
			return true
		}
	}
	return false
}
