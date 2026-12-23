package services_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"goravel/app/services"
)

func TestLineOAuthProviderBuildsAuthorizationURLWithoutSecret(t *testing.T) {
	t.Parallel()

	provider := services.NewLineOAuthProvider(services.LineOAuthConfig{
		ChannelID:     "line-channel",
		ChannelSecret: "line-secret",
		CallbackURL:   "https://shop.example.test/line/callback",
		AuthorizeURL:  "https://access.line.me/oauth2/v2.1/authorize",
		TokenURL:      "https://api.line.me/oauth2/v2.1/token",
		VerifyURL:     "https://api.line.me/oauth2/v2.1/verify",
		Client:        http.DefaultClient,
	})
	authorizationURL, err := provider.AuthorizationURL("state-value", "nonce-value")
	require.NoError(t, err)
	require.NotContains(t, authorizationURL, "line-secret")
	parsed, err := url.Parse(authorizationURL)
	require.NoError(t, err)
	require.Equal(t, "line-channel", parsed.Query().Get("client_id"))
	require.Equal(t, "state-value", parsed.Query().Get("state"))
	require.Equal(t, "nonce-value", parsed.Query().Get("nonce"))
	require.Equal(t, "code", parsed.Query().Get("response_type"))
	require.Contains(t, parsed.Query().Get("scope"), "openid")
}

func TestLineOAuthProviderExchangesCodeAndVerifiesProfile(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		require.NoError(t, request.ParseForm())
		switch request.URL.Path {
		case "/token":
			require.Equal(t, "line-channel", request.Form.Get("client_id"))
			require.Equal(t, "line-secret", request.Form.Get("client_secret"))
			require.Equal(t, "authorization-code", request.Form.Get("code"))
			_, _ = io.WriteString(writer, `{"id_token":"line-id-token","access_token":"line-access-token"}`)
		case "/verify":
			require.Equal(t, "line-id-token", request.Form.Get("id_token"))
			require.Equal(t, "line-channel", request.Form.Get("client_id"))
			_, _ = io.WriteString(writer, `{"sub":"line-subject","name":"LINE 會員","email":"line@example.test"}`)
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	provider := services.NewLineOAuthProvider(services.LineOAuthConfig{
		ChannelID:     "line-channel",
		ChannelSecret: "line-secret",
		CallbackURL:   "https://shop.example.test/line/callback",
		AuthorizeURL:  server.URL + "/authorize",
		TokenURL:      server.URL + "/token",
		VerifyURL:     server.URL + "/verify",
		Client:        server.Client(),
	})
	profile, err := provider.Exchange("authorization-code")
	require.NoError(t, err)
	require.Equal(t, "line-subject", profile.Subject)
	require.Equal(t, "LINE 會員", profile.Name)
	require.Equal(t, "line@example.test", profile.Email)
}

func TestLineOAuthStateIsShortLivedAndSingleUse(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.January, 8, 9, 0, 0, 0, time.UTC)
	state, err := services.NewLineOAuthState(now, 10*time.Minute)
	require.NoError(t, err)
	require.NotEmpty(t, state.State)
	require.NotEmpty(t, state.Nonce)
	require.NoError(t, state.Validate(state.State, now.Add(time.Minute)))
	require.NoError(t, state.Consume(state.State, now.Add(time.Minute)))
	require.Error(t, state.Consume(state.State, now.Add(time.Minute)))
	require.Error(t, state.Validate("forged", now.Add(time.Minute)))

	expired, err := services.NewLineOAuthState(now, time.Minute)
	require.NoError(t, err)
	require.False(t, strings.Contains(expired.State, "line-secret"))
	require.Error(t, expired.Validate(expired.State, now.Add(2*time.Minute)))
}
