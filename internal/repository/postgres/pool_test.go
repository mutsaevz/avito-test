package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNewPool_InvalidDSN(t *testing.T) {
	_, err := NewPool(context.Background(), "")
	require.Error(t, err)
}

func TestNewPool_ParseFails(t *testing.T) {
	_, err := NewPool(context.Background(), "not-a-postgres-dsn")
	require.Error(t, err)
}

func TestNewPool_ConnectRefused(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	// Неслушающий порт — быстрый отказ, покрывает ветку Ping без живой БД.
	_, err := NewPool(ctx, "postgres://x:y@127.0.0.1:65533/postgres?sslmode=disable")
	require.Error(t, err)
}
