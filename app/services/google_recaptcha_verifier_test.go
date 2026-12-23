package services_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"goravel/app/services"
)

func TestGoogleRecaptchaVerifierPostsProviderContract(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		require.Equal(t, http.MethodPost, request.Method)
		require.NoError(t, request.ParseForm())
		require.Equal(t, "recaptcha-secret", request.Form.Get("secret"))
		require.Equal(t, "recaptcha-token", request.Form.Get("response"))
		require.Equal(t, "203.0.113.60", request.Form.Get("remoteip"))
		_, _ = io.WriteString(writer, `{"success":true,"score":0.8,"action":"login"}`)
	}))
	defer server.Close()

	verifier := services.NewGoogleRecaptchaVerifier(
		&http.Client{Timeout: time.Second},
		server.URL,
		"recaptcha-secret",
	)
	result, err := verifier.Verify("recaptcha-token", "203.0.113.60")
	require.NoError(t, err)
	require.True(t, result.Success)
	require.Equal(t, 0.8, result.Score)
	require.Equal(t, "login", result.Action)
}

func TestGoogleRecaptchaVerifierClassifiesUnavailableWithoutSecrets(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		time.Sleep(100 * time.Millisecond)
		_, _ = io.WriteString(writer, `{"success":true}`)
	}))
	defer server.Close()

	verifier := services.NewGoogleRecaptchaVerifier(
		&http.Client{Timeout: 10 * time.Millisecond},
		server.URL,
		"recaptcha-secret",
	)
	_, err := verifier.Verify("recaptcha-token", "203.0.113.61")
	require.ErrorIs(t, err, services.ErrRecaptchaProviderUnavailable)
	require.False(t, strings.Contains(err.Error(), "recaptcha-secret"))
	require.False(t, strings.Contains(err.Error(), "recaptcha-token"))
}
