package feature

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"goravel/tests"
)

func TestAdminLoginPageIsTraditionalChineseWithoutRememberMe(t *testing.T) {
	response, err := (&tests.TestCase{}).Http(t).Get("/admin/login")
	require.NoError(t, err)
	response.AssertOk()
	response.AssertSee([]string{"管理員登入", `name="account"`, `name="password"`, `name="_token"`}, false)
	response.AssertDontSee([]string{"記住我", "remember", "AdminLTE", "password_hash"})
}

func TestAdminStatusTemplateIncludesCSRFToken(t *testing.T) {
	template, err := os.ReadFile("../../resources/views/admin/status.tmpl")
	require.NoError(t, err)
	require.Contains(t, string(template), `name="_token"`)
}
