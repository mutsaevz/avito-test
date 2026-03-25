package service

import (
	"context"
	"testing"
	"time"

	"github.com/avito-test/room-booking/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestListRooms_InvalidRole(t *testing.T) {
	svc := New(newMemoryStore(), "secret")
	_, err := svc.ListRooms(context.Background(), domain.Role("guest"))
	require.Error(t, err)
	var ae *domain.AppError
	require.ErrorAs(t, err, &ae)
	require.Equal(t, domain.CodeUnauthorized, ae.Code)
}

func TestListSlots_InvalidRole(t *testing.T) {
	svc := New(newMemoryStore(), "secret")
	day := time.Date(2026, 3, 24, 0, 0, 0, 0, time.UTC)
	_, err := svc.ListAvailableSlotsForDate(context.Background(), domain.Role("guest"), uuid.New(), day)
	require.Error(t, err)
}
