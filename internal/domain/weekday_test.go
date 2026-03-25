package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAPIWeekdayFromTime(t *testing.T) {
	// 2024-06-10 — понедельник (UTC): в API это день 1.
	mon := time.Date(2024, 6, 10, 12, 0, 0, 0, time.UTC)
	require.Equal(t, 1, APIWeekdayFromTime(mon))

	// 2024-06-16 — воскресенье: в API это день 7.
	sun := time.Date(2024, 6, 16, 12, 0, 0, 0, time.UTC)
	require.Equal(t, 7, APIWeekdayFromTime(sun))
}

func TestDayAllowed(t *testing.T) {
	require.True(t, DayAllowed([]int{1, 3, 5}, 3))
	require.False(t, DayAllowed([]int{1, 3, 5}, 2))
}
