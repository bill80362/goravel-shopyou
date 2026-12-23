package feature

import (
	"testing"

	"github.com/stretchr/testify/require"

	"goravel/tests"
)

func TestMemberAuthPagesRenderTraditionalChineseForms(t *testing.T) {
	for _, scenario := range []struct {
		path     string
		expected []string
		csrf     bool
	}{
		{path: "/register", expected: []string{"註冊會員", `name="email"`, `name="password"`, `name="name"`, `name="phone"`}, csrf: true},
		{path: "/login", expected: []string{"會員登入", `name="email"`, `name="password"`}, csrf: true},
		{path: "/email/verify/status", expected: []string{"Email 驗證", "驗證狀態"}},
		{path: "/password/reset", expected: []string{"重設密碼", `name="email"`}, csrf: true},
		{path: "/password/reset/sample-token", expected: []string{"設定新密碼", `name="password"`, `name="password_confirmation"`}, csrf: true},
	} {
		t.Run(scenario.path, func(t *testing.T) {
			response, err := (&tests.TestCase{}).Http(t).Get(scenario.path)
			require.NoError(t, err)
			response.AssertOk()
			response.AssertSee(scenario.expected, false)
			if scenario.csrf {
				response.AssertSee([]string{`name="_token"`}, false)
			}
			response.AssertDontSee([]string{"sample-token", "password_hash"})
			response.AssertDontSee([]string{"google.com/recaptcha"})
		})
	}
}
