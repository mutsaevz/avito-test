package service

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/avito-test/room-booking/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

// memoryStore — потокобезопасное in-memory хранилище для тестов и локальных сценариев.
// В продакшене основной реализацией остаётся PostgreSQL (пакет repository/postgres).
type memoryStore struct {
	mu        sync.Mutex
	rooms     map[uuid.UUID]domain.Room
	schedules map[uuid.UUID]domain.Schedule // ключ — roomID
	slots     map[uuid.UUID]domain.Slot
	bookings  map[uuid.UUID]domain.Booking
}

func newMemoryStore() *memoryStore {
	return &memoryStore{
		rooms:     map[uuid.UUID]domain.Room{},
		schedules: map[uuid.UUID]domain.Schedule{},
		slots:     map[uuid.UUID]domain.Slot{},
		bookings:  map[uuid.UUID]domain.Booking{},
	}
}

func (m *memoryStore) CreateRoom(ctx context.Context, r *domain.Room) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rooms[r.ID] = *r
	return nil
}

func (m *memoryStore) ListRooms(ctx context.Context) ([]domain.Room, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]domain.Room, 0, len(m.rooms))
	for _, v := range m.rooms {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (m *memoryStore) GetRoomByID(ctx context.Context, id uuid.UUID) (*domain.Room, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.rooms[id]
	if !ok {
		return nil, nil
	}
	cp := r
	return &cp, nil
}

func (m *memoryStore) CreateSchedule(ctx context.Context, s *domain.Schedule) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.schedules[s.RoomID]; ok {
		return &pgconn.PgError{Code: "23505"}
	}
	m.schedules[s.RoomID] = *s
	return nil
}

func (m *memoryStore) GetScheduleByRoomID(ctx context.Context, roomID uuid.UUID) (*domain.Schedule, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.schedules[roomID]
	if !ok {
		return nil, nil
	}
	cp := s
	return &cp, nil
}

func (m *memoryStore) ScheduleExists(ctx context.Context, roomID uuid.UUID) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.schedules[roomID]
	return ok, nil
}

func (m *memoryStore) EnsureSlot(ctx context.Context, s domain.Slot) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.slots[s.ID]; !ok {
		m.slots[s.ID] = s
	}
	return nil
}

func (m *memoryStore) GetSlotByID(ctx context.Context, id uuid.UUID) (*domain.Slot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.slots[id]
	if !ok {
		return nil, nil
	}
	cp := s
	return &cp, nil
}

func (m *memoryStore) ListAvailableSlots(ctx context.Context, roomID uuid.UUID, dayStart time.Time) ([]domain.Slot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	dayEnd := dayStart.Add(24 * time.Hour)
	var out []domain.Slot
	for _, s := range m.slots {
		if s.RoomID != roomID {
			continue
		}
		if s.Start.Before(dayStart) || !s.Start.Before(dayEnd) {
			continue
		}
		busy := false
		for _, b := range m.bookings {
			if b.SlotID == s.ID && b.Status == domain.BookingActive {
				busy = true
				break
			}
		}
		if !busy {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start.Before(out[j].Start) })
	return out, nil
}

func (m *memoryStore) CreateBooking(ctx context.Context, b *domain.Booking) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, x := range m.bookings {
		if x.SlotID == b.SlotID && x.Status == domain.BookingActive {
			return &pgconn.PgError{Code: "23505"}
		}
	}
	m.bookings[b.ID] = *b
	return nil
}

func (m *memoryStore) GetBookingByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.bookings[id]
	if !ok {
		return nil, nil
	}
	cp := b
	return &cp, nil
}

func (m *memoryStore) SetBookingCancelled(ctx context.Context, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.bookings[id]
	if !ok {
		return nil
	}
	if b.Status == domain.BookingActive {
		b.Status = domain.BookingCancelled
		m.bookings[id] = b
	}
	return nil
}

func (m *memoryStore) ListAllBookings(ctx context.Context, offset, limit int) ([]domain.Booking, int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	list := make([]domain.Booking, 0, len(m.bookings))
	for _, b := range m.bookings {
		list = append(list, b)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].CreatedAt.After(list[j].CreatedAt) })
	total := int64(len(list))
	if offset > len(list) {
		return []domain.Booking{}, total, nil
	}
	end := offset + limit
	if end > len(list) {
		end = len(list)
	}
	return list[offset:end], total, nil
}

func (m *memoryStore) ListMyFutureBookings(ctx context.Context, userID uuid.UUID, nowUTC time.Time) ([]domain.Booking, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.Booking
	for _, b := range m.bookings {
		if b.UserID != userID {
			continue
		}
		s := m.slots[b.SlotID]
		if s.Start.Before(nowUTC) {
			continue
		}
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool {
		return m.slots[out[i].SlotID].Start.Before(m.slots[out[j].SlotID].Start)
	})
	return out, nil
}
