package commands

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAdminCommandSignaturesDoNotExposePasswordFlags(t *testing.T) {
	t.Parallel()

	for _, command := range []interface {
		Signature() string
	}{
		&AdminCreateCommand{},
		&AdminResetPasswordCommand{},
		&AdminUnlockCommand{},
	} {
		require.NotEmpty(t, command.Signature())
	}

	require.Equal(t, "admin:create", (&AdminCreateCommand{}).Signature())
	require.Equal(t, "admin:reset-password", (&AdminResetPasswordCommand{}).Signature())
	require.Equal(t, "admin:unlock", (&AdminUnlockCommand{}).Signature())
}
