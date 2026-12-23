package models

import "strings"

func NormalizeAdminAccount(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}
