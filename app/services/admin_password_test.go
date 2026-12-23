package services_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"goravel/app/services"
)

func TestValidateAdminPassword(t *testing.T) {
	t.Parallel()

	require.NoError(t, services.ValidateAdminPassword("Abcdefg1"))
	for _, password := range []string{
		"",
		"Abc12",
		"abcdefgh",
		"12345678",
	} {
		require.Error(t, services.ValidateAdminPassword(password), password)
	}
}
