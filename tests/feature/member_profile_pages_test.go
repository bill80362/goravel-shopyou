package feature

import (
	"bytes"
	"html/template"
	"testing"

	"github.com/stretchr/testify/require"

	"goravel/tests"
)

func TestMemberProfilePagesRequireLogin(t *testing.T) {
	for _, path := range []string{"/member/profile", "/member/delete"} {
		response, err := (&tests.TestCase{}).Http(t).Get(path)
		require.NoError(t, err)
		response.AssertUnauthorized()
	}
}

func TestMemberProfileTemplatesExposeReauthenticationControls(t *testing.T) {
	t.Parallel()

	profile, err := template.ParseFiles("../../resources/views/member/profile.tmpl")
	require.NoError(t, err)
	var profileOutput bytes.Buffer
	require.NoError(t, profile.ExecuteTemplate(&profileOutput, "member/profile.tmpl", map[string]any{
		"csrfToken": "csrf",
		"name":      "測試會員",
		"phone":     "0912345678",
		"email":     "member@example.test",
		"providers": []string{"email", "line"},
	}))
	require.Contains(t, profileOutput.String(), `name="current_password"`)
	require.Contains(t, profileOutput.String(), "已綁定 provider")

	deletion, err := template.ParseFiles("../../resources/views/member/delete.tmpl")
	require.NoError(t, err)
	var deletionOutput bytes.Buffer
	require.NoError(t, deletion.ExecuteTemplate(&deletionOutput, "member/delete.tmpl", map[string]any{
		"csrfToken":   "csrf",
		"hasPassword": true,
	}))
	require.Contains(t, deletionOutput.String(), `name="password"`)
	require.Contains(t, deletionOutput.String(), "刪除帳號後無法復原")
	require.Contains(t, deletionOutput.String(), "LINE")
}
