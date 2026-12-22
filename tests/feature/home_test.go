package feature

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"goravel/tests"
)

func TestHomeReturnsShopYouPlaceholder(t *testing.T) {
	response, err := (&tests.TestCase{}).Http(t).Get("/")
	require.NoError(t, err)
	response.AssertOk()

	require.True(t, strings.HasPrefix(
		response.Headers().Get("Content-Type"),
		"text/html",
	))
	content, err := response.Content()
	require.NoError(t, err)
	require.Contains(t, content, "ShopYou")
}
