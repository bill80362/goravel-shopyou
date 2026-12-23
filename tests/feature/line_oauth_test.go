package feature

import (
	"testing"

	"github.com/stretchr/testify/require"

	"goravel/tests"
)

func TestLineLoginWithoutProviderConfigurationIsUnavailable(t *testing.T) {
	response, err := (&tests.TestCase{}).Http(t).Get("/line/login")
	require.NoError(t, err)
	response.AssertServiceUnavailable()
}

func TestLineCallbackRejectsMissingServerState(t *testing.T) {
	response, err := (&tests.TestCase{}).Http(t).Get(
		"/line/callback?state=forged&code=authorization-code",
	)
	require.NoError(t, err)
	response.AssertBadRequest()
	session, err := response.Session()
	require.NoError(t, err)
	_, exists := session["member_id"]
	require.False(t, exists)
}
