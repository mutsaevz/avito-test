package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoad_UsesDefaultsWhenEmpty(t *testing.T) {
	_ = os.Setenv("DATABASE_URL", "")
	_ = os.Setenv("JWT_SECRET", "")
	_ = os.Setenv("HTTP_ADDR", "")
	_ = os.Setenv("MIGRATIONS_PATH", "")
	t.Cleanup(func() {
		_ = os.Unsetenv("DATABASE_URL")
		_ = os.Unsetenv("JWT_SECRET")
		_ = os.Unsetenv("HTTP_ADDR")
		_ = os.Unsetenv("MIGRATIONS_PATH")
	})
	c := Load()
	require.NotEmpty(t, c.DatabaseURL)
	require.NotEmpty(t, c.JWTSecret)
	require.Equal(t, ":8080", c.HTTPAddr)
	require.Equal(t, "./migrations", c.MigrationsPath)
}
