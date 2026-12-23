package feature

import (
	"bytes"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"

	"goravel/tests"
)

func TestRegisterRejectsInvalidPassword(t *testing.T) {
	request := (&tests.TestCase{}).Http(t)
	page, err := request.Get("/register")
	require.NoError(t, err)
	content, err := page.Content()
	require.NoError(t, err)
	matches := regexp.MustCompile(`name="_token" value="([^"]+)"`).FindStringSubmatch(content)
	require.Len(t, matches, 2)

	response, err := (&tests.TestCase{}).Http(t).
		WithCookies(page.Cookies()).
		WithHeader("X-CSRF-TOKEN", matches[1]).
		Post(
			"/register",
			bytes.NewBufferString(`{"email":"member@example.test","password":"password","name":"會員","phone":"0912345678"}`),
		)
	require.NoError(t, err)
	response.AssertStatus(422)
}
