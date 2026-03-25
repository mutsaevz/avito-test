package service

import (
	"context"
	"testing"
	"time"

	"github.com/avito-test/room-booking/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// mockStore — минимальная заглушка Store для изолированных юнит-тестов сервиса.
type mockStore struct {
	slotByID      map[uuid.UUID]*domain.Slot
	createdBookings []*domain.Booking
}

func (m *mockStore) CreateRoom(ctx context.Context, r *domain.Room) error         { return nil }
func (m *mockStore) ListRooms(ctx context.Context) ([]domain.Room, error)       { return nil, nil }
func (m *mockStore) GetRoomByID(ctx context.Context, id uuid.UUID) (*domain.Room, error) {
	return nil, nil
}
func (m *mockStore) CreateSchedule(ctx context.Context, s *domain.Schedule) error { return nil }
func (m *mockStore) GetScheduleByRoomID(ctx context.Context, roomID uuid.UUID) (*domain.Schedule, error) {
	return nil, nil
}
func (m *mockStore) ScheduleExists(ctx context.Context, roomID uuid.UUID) (bool, error) {
	return false, nil
}
func (m *mockStore) EnsureSlot(ctx context.Context, s domain.Slot) error { return nil }
func (m *mockStore) GetSlotByID(ctx context.Context, id uuid.UUID) (*domain.Slot, error) {
	if m.slotByID == nil {
		return nil, nil
	}
	return m.slotByID[id], nil
}
func (m *mockStore) ListAvailableSlots(ctx context.Context, roomID uuid.UUID, dayStart time.Time) ([]domain.Slot, error) {
	return nil, nil
}
func (m *mockStore) CreateBooking(ctx context.Context, b *domain.Booking) error {
	m.createdBookings = append(m.createdBookings, b)
	return nil
}
func (m *mockStore) GetBookingByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	return nil, nil
}
func (m *mockStore) SetBookingCancelled(ctx context.Context, id uuid.UUID) error { return nil }
func (m *mockStore) ListAllBookings(ctx context.Context, offset, limit int) ([]domain.Booking, int64, error) {
	return nil, 0, nil
}
func (m *mockStore) ListMyFutureBookings(ctx context.Context, userID uuid.UUID, nowUTC time.Time) ([]domain.Booking, error) {
	return nil, nil
}

func TestCreateBooking_PastSlotRejected(t *testing.T) {
	sid := uuid.New()
	past := time.Now().UTC().Add(-2 * time.Hour)
	st := &mockStore{
		slotByID: map[uuid.UUID]*domain.Slot{
			sid: {ID: sid, RoomID: uuid.New(), Start: past, End: past.Add(30 * time.Minute)},
		},
	}
	svc := New(st, "secret")
	uid := DummyRegularID
	_, err := svc.CreateBooking(context.Background(), domain.RoleUser, uid, sid, false)
	require.Error(t, err)
	var ae *domain.AppError
	require.ErrorAs(t, err, &ae)
	require.Equal(t, domain.CodeInvalidRequest, ae.Code)
}

func TestCreateBooking_AdminForbidden(t *testing.T) {
	sid := uuid.New()
	future := time.Now().UTC().Add(2 * time.Hour)
	st := &mockStore{
		slotByID: map[uuid.UUID]*domain.Slot{
			sid: {ID: sid, RoomID: uuid.New(), Start: future, End: future.Add(30 * time.Minute)},
		},
	}
	svc := New(st, "secret")
	_, err := svc.CreateBooking(context.Background(), domain.RoleAdmin, DummyAdminUserID, sid, false)
	require.Error(t, err)
	var ae *domain.AppError
	require.ErrorAs(t, err, &ae)
	require.Equal(t, domain.CodeForbidden, ae.Code)
}

func TestCancelBooking_Idempotent(t *testing.T) {
	bid := uuid.New()
	uid := DummyRegularID
	b := &domain.Booking{ID: bid, UserID: uid, Status: domain.BookingCancelled}
	st := &stubCancelStore{b: b}
	svc := New(st, "secret")
	out, err := svc.CancelBooking(context.Background(), domain.RoleUser, uid, bid)
	require.NoError(t, err)
	require.Equal(t, domain.BookingCancelled, out.Status)
}

type stubCancelStore struct {
	mockStore
	b *domain.Booking
}

func (s *stubCancelStore) GetBookingByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	if id == s.b.ID {
		cp := *s.b
		return &cp, nil
	}
	return nil, nil
}
