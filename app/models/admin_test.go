package models

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeAdminAccount(t *testing.T) {
	t.Parallel()

	require.Equal(t, "shop-admin", NormalizeAdminAccount("  SHOP-ADMIN  "))
	require.Empty(t, NormalizeAdminAccount("   "))
}
