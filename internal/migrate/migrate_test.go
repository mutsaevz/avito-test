package migrate

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUp_MissingDirectory(t *testing.T) {
	// Проверяем, что при несуществующем каталоге мы не доходим до обращения к БД.
	ctx := context.Background()
	err := Up(ctx, nil, filepath.Join(t.TempDir(), "missing-subdir-xyz"))
	require.Error(t, err)
}

func TestUp_EmptyDirNoSQL(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	err := Up(ctx, nil, dir)
	require.Error(t, err)
	require.Contains(t, err.Error(), "no sql migrations")
}
