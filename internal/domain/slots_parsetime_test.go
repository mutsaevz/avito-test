package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestParseHHMM(t *testing.T) {
	day := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)
	got, err := ParseHHMM(day, "09:30")
	require.NoError(t, err)
	require.Equal(t, "2024-06-10T09:30:00Z", got.UTC().Format(time.RFC3339))
}

func TestParseHHMM_Invalid(t *testing.T) {
	day := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)
	_, err := ParseHHMM(day, "99:99")
	require.Error(t, err)
}
