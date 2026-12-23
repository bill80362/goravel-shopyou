package feature

import (
	"testing"

	"github.com/stretchr/testify/require"

	"goravel/tests"
)

func TestMemberStatusRequiresValidLoginSession(t *testing.T) {
	response, err := (&tests.TestCase{}).Http(t).Get("/member/status")
	require.NoError(t, err)
	response.AssertUnauthorized()
}
