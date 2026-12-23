package models

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeEmail(t *testing.T) {
	t.Parallel()

	require.Equal(t, "member@example.test", NormalizeEmail("  Member@Example.Test  "))
}
