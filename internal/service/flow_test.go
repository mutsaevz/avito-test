package service

import (
	"context"
	"testing"
	"time"

	"github.com/avito-test/room-booking/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestFlow_CreateRoomAndList(t *testing.T) {
	st := newMemoryStore()
	svc := New(st, "secret")
	ctx := context.Background()
	r, err := svc.CreateRoom(ctx, domain.RoleAdmin, "R1", nil, nil)
	require.NoError(t, err)
	list, err := svc.ListRooms(ctx, domain.RoleUser)
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.Equal(t, r.ID, list[0].ID)
}

func TestFlow_CreateRoomForbiddenForUser(t *testing.T) {
	svc := New(newMemoryStore(), "secret")
	_, err := svc.CreateRoom(context.Background(), domain.RoleUser, "X", nil, nil)
	require.Error(t, err)
	var ae *domain.AppError
	require.ErrorAs(t, err, &ae)
	require.Equal(t, domain.CodeForbidden, ae.Code)
}

func TestFlow_ScheduleDuplicate(t *testing.T) {
	st := newMemoryStore()
	svc := New(st, "secret")
	ctx := context.Background()
	rid := uuid.New()
	st.rooms[rid] = domain.Room{ID: rid, Name: "r", CreatedAt: time.Now().UTC()}
	_, err := svc.CreateSchedule(ctx, domain.RoleAdmin, rid, []int{1}, "09:00", "18:00")
	require.NoError(t, err)
	_, err = svc.CreateSchedule(ctx, domain.RoleAdmin, rid, []int{1}, "10:00", "19:00")
	require.Error(t, err)
	var ae *domain.AppError
	require.ErrorAs(t, err, &ae)
	require.Equal(t, domain.CodeScheduleExists, ae.Code)
}

func TestFlow_ListSlotsMaterializes(t *testing.T) {
	st := newMemoryStore()
	svc := New(st, "secret")
	ctx := context.Background()
	rid := uuid.New()
	st.rooms[rid] = domain.Room{ID: rid, Name: "r", CreatedAt: time.Now().UTC()}
	_, err := svc.CreateSchedule(ctx, domain.RoleAdmin, rid, []int{1, 2, 3, 4, 5, 6, 7}, "09:00", "10:00")
	require.NoError(t, err)
	day := time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC) // понедельник
	slots, err := svc.ListAvailableSlotsForDate(ctx, domain.RoleUser, rid, day)
	require.NoError(t, err)
	require.Len(t, slots, 2)
}

func TestFlow_DoubleBookingConflict(t *testing.T) {
	st := newMemoryStore()
	svc := New(st, "secret")
	ctx := context.Background()
	rid := uuid.New()
	st.rooms[rid] = domain.Room{ID: rid, Name: "r", CreatedAt: time.Now().UTC()}
	// Расписание на все дни недели, чтобы любая дата +48h имела слоты.
	_, err := svc.CreateSchedule(ctx, domain.RoleAdmin, rid, []int{1, 2, 3, 4, 5, 6, 7}, "09:00", "10:00")
	require.NoError(t, err)
	day := time.Now().UTC().Add(72 * time.Hour)
	day = time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
	slots, err := svc.ListAvailableSlotsForDate(ctx, domain.RoleUser, rid, day)
	require.NoError(t, err)
	require.NotEmpty(t, slots)
	sid := slots[0].ID
	require.False(t, st.slots[sid].Start.Before(time.Now().UTC()), "slot must be in the future for booking")
	_, err = svc.CreateBooking(ctx, domain.RoleUser, DummyRegularID, sid, false)
	require.NoError(t, err)
	_, err = svc.CreateBooking(ctx, domain.RoleUser, DummyRegularID, sid, false)
	require.Error(t, err)
	var ae *domain.AppError
	require.ErrorAs(t, err, &ae)
	require.Equal(t, domain.CodeSlotAlreadyBooked, ae.Code)
}

func TestFlow_AdminBookingsListForbidden(t *testing.T) {
	svc := New(newMemoryStore(), "secret")
	_, _, err := svc.ListBookingsAdmin(context.Background(), domain.RoleUser, 1, 20)
	require.Error(t, err)
	var ae *domain.AppError
	require.ErrorAs(t, err, &ae)
	require.Equal(t, domain.CodeForbidden, ae.Code)
}
