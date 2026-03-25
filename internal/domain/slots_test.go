package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestSlotIDFor_Deterministic(t *testing.T) {
	rid := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	start := time.Date(2024, 6, 10, 9, 0, 0, 0, time.UTC)
	id1 := SlotIDFor(rid, start)
	id2 := SlotIDFor(rid, start)
	require.Equal(t, id1, id2)
	require.NotEqual(t, uuid.Nil, id1)
}

func TestGenerateDaySlots_MondayWindow(t *testing.T) {
	// Понедельник 2024-06-10, окно 09:00–10:30 UTC → три слота по 30 минут.
	day := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)
	slots, err := GenerateDaySlots(day, []int{1}, "09:00", "10:30")
	require.NoError(t, err)
	require.Len(t, slots, 3)
	require.Equal(t, "2024-06-10T09:00:00Z", slots[0].Start.UTC().Format(time.RFC3339))
	require.Equal(t, "2024-06-10T09:30:00Z", slots[0].End.UTC().Format(time.RFC3339))
}

func TestGenerateDaySlots_WrongWeekday(t *testing.T) {
	// Вторник при расписании только на понедельник — пустой список без ошибки.
	tue := time.Date(2024, 6, 11, 0, 0, 0, 0, time.UTC)
	slots, err := GenerateDaySlots(tue, []int{1}, "09:00", "18:00")
	require.NoError(t, err)
	require.Empty(t, slots)
}

func TestGenerateDaySlots_InvalidWindow(t *testing.T) {
	mon := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)
	_, err := GenerateDaySlots(mon, []int{1}, "18:00", "09:00")
	require.Error(t, err)
}
