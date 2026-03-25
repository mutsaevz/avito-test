package service

import (
	"context"
	"time"

	"github.com/avito-test/room-booking/internal/domain"
	"github.com/google/uuid"
)

// Store — контракт доступа к данным для сервисного слоя.
// Реализуется пакетом postgres; в юнит-тестах подменяется моком.
type Store interface {
	CreateRoom(ctx context.Context, r *domain.Room) error
	ListRooms(ctx context.Context) ([]domain.Room, error)
	GetRoomByID(ctx context.Context, id uuid.UUID) (*domain.Room, error)

	CreateSchedule(ctx context.Context, s *domain.Schedule) error
	GetScheduleByRoomID(ctx context.Context, roomID uuid.UUID) (*domain.Schedule, error)
	ScheduleExists(ctx context.Context, roomID uuid.UUID) (bool, error)

	EnsureSlot(ctx context.Context, s domain.Slot) error
	GetSlotByID(ctx context.Context, id uuid.UUID) (*domain.Slot, error)
	ListAvailableSlots(ctx context.Context, roomID uuid.UUID, dayStart time.Time) ([]domain.Slot, error)

	CreateBooking(ctx context.Context, b *domain.Booking) error
	GetBookingByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error)
	SetBookingCancelled(ctx context.Context, id uuid.UUID) error
	ListAllBookings(ctx context.Context, offset, limit int) ([]domain.Booking, int64, error)
	ListMyFutureBookings(ctx context.Context, userID uuid.UUID, nowUTC time.Time) ([]domain.Booking, error)
}
