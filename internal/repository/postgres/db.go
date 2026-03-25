// Package postgres — слой репозитория: только SQL, транзакции на уровне вызовов и маппинг в domain.
//
// Назначение каждого метода совпадает с контрактом service.Store: сервис вызывает эти функции,
// не зная о формате таблиц. Так проще подменить хранилище в тестах и изолировать схему БД.
package postgres

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/avito-test/room-booking/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Pool оборачивает *pgxpool.Pool, чтобы при необходимости подменить в тестах.
type Pool struct {
	P *pgxpool.Pool
}

// NewPool создаёт пул соединений и проверяет доступность БД одним Ping.
func NewPool(ctx context.Context, dsn string) (*Pool, error) {
	dsn = strings.TrimSpace(dsn)
	if dsn == "" {
		return nil, errors.New("postgres: empty database URL")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	p, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := p.Ping(ctx); err != nil {
		p.Close()
		return nil, err
	}
	return &Pool{P: p}, nil
}

func (p *Pool) Close() {
	p.P.Close()
}

// --- Rooms ---

// CreateRoom сохраняет новую переговорку (идентификатор генерирует сервис).
func (p *Pool) CreateRoom(ctx context.Context, r *domain.Room) error {
	_, err := p.P.Exec(ctx, `
		INSERT INTO rooms (id, name, description, capacity, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, r.ID, r.Name, r.Description, r.Capacity, r.CreatedAt)
	return err
}

// ListRooms возвращает все переговорки в порядке создания (для стабильного списка в UI).
func (p *Pool) ListRooms(ctx context.Context) ([]domain.Room, error) {
	rows, err := p.P.Query(ctx, `
		SELECT id, name, description, capacity, created_at FROM rooms ORDER BY created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Room
	for rows.Next() {
		var r domain.Room
		if err := rows.Scan(&r.ID, &r.Name, &r.Description, &r.Capacity, &r.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}

// GetRoomByID читает переговорку; (nil, nil) означает «не найдено» — так договорились в сервисе.
func (p *Pool) GetRoomByID(ctx context.Context, id uuid.UUID) (*domain.Room, error) {
	var r domain.Room
	err := p.P.QueryRow(ctx, `
		SELECT id, name, description, capacity, created_at FROM rooms WHERE id = $1
	`, id).Scan(&r.ID, &r.Name, &r.Description, &r.Capacity, &r.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// --- Schedules ---

// CreateSchedule вставляет строку расписания; уникальность «одна запись на комнату» обеспечивает БД.
func (p *Pool) CreateSchedule(ctx context.Context, s *domain.Schedule) error {
	_, err := p.P.Exec(ctx, `
		INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, s.ID, s.RoomID, s.DaysOfWeek, s.StartTime, s.EndTime, s.CreatedAt)
	return err
}

// GetScheduleByRoomID нужен, чтобы понять, доступна ли комната для генерации слотов.
func (p *Pool) GetScheduleByRoomID(ctx context.Context, roomID uuid.UUID) (*domain.Schedule, error) {
	var s domain.Schedule
	err := p.P.QueryRow(ctx, `
		SELECT id, room_id, days_of_week, start_time, end_time, created_at
		FROM schedules WHERE room_id = $1
	`, roomID).Scan(&s.ID, &s.RoomID, &s.DaysOfWeek, &s.StartTime, &s.EndTime, &s.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// ScheduleExists — явная проверка до INSERT, чтобы вернуть доменную 409, а не только ошибку СУБД.
func (p *Pool) ScheduleExists(ctx context.Context, roomID uuid.UUID) (bool, error) {
	var n int
	err := p.P.QueryRow(ctx, `SELECT COUNT(1) FROM schedules WHERE room_id = $1`, roomID).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// --- Slots ---

// EnsureSlot делает идемпотентную вставку слота (материализация «ленивым» способом при листинге).
func (p *Pool) EnsureSlot(ctx context.Context, s domain.Slot) error {
	_, err := p.P.Exec(ctx, `
		INSERT INTO slots (id, room_id, start_ts, end_ts)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO NOTHING
	`, s.ID, s.RoomID, s.Start, s.End)
	return err
}

// GetSlotByID используется при создании брони, чтобы убедиться, что слот существует и получить время начала.
func (p *Pool) GetSlotByID(ctx context.Context, id uuid.UUID) (*domain.Slot, error) {
	var s domain.Slot
	err := p.P.QueryRow(ctx, `
		SELECT id, room_id, start_ts, end_ts FROM slots WHERE id = $1
	`, id).Scan(&s.ID, &s.RoomID, &s.Start, &s.End)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// ListAvailableSlots — ключевой запрос для нагруженного эндпоинта: фильтр по дню + анти-join активных броней.
func (p *Pool) ListAvailableSlots(ctx context.Context, roomID uuid.UUID, dayStart time.Time) ([]domain.Slot, error) {
	dayEnd := dayStart.Add(24 * time.Hour)
	rows, err := p.P.Query(ctx, `
		SELECT s.id, s.room_id, s.start_ts, s.end_ts
		FROM slots s
		WHERE s.room_id = $1 AND s.start_ts >= $2 AND s.start_ts < $3
		  AND NOT EXISTS (
		    SELECT 1 FROM bookings b WHERE b.slot_id = s.id AND b.status = 'active'
		  )
		ORDER BY s.start_ts ASC
	`, roomID, dayStart, dayEnd)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Slot
	for rows.Next() {
		var s domain.Slot
		if err := rows.Scan(&s.ID, &s.RoomID, &s.Start, &s.End); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// --- Bookings ---

// CreateBooking вставляет бронь; конфликт по частичному уникальному индексу означает «слот занят».
func (p *Pool) CreateBooking(ctx context.Context, b *domain.Booking) error {
	_, err := p.P.Exec(ctx, `
		INSERT INTO bookings (id, slot_id, user_id, status, conference_link, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, b.ID, b.SlotID, b.UserID, string(b.Status), b.ConferenceLink, b.CreatedAt)
	return err
}

// GetBookingByID нужен для отмены и проверки владельца.
func (p *Pool) GetBookingByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	var b domain.Booking
	var status string
	err := p.P.QueryRow(ctx, `
		SELECT id, slot_id, user_id, status, conference_link, created_at
		FROM bookings WHERE id = $1
	`, id).Scan(&b.ID, &b.SlotID, &b.UserID, &status, &b.ConferenceLink, &b.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	b.Status = domain.BookingStatus(status)
	return &b, nil
}

// SetBookingCancelled переводит активную бронь в cancelled; для уже отменённой — no-op на уровне SQL.
func (p *Pool) SetBookingCancelled(ctx context.Context, id uuid.UUID) error {
	ct, err := p.P.Exec(ctx, `UPDATE bookings SET status = 'cancelled' WHERE id = $1 AND status = 'active'`, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		// уже отменена — не ошибка; вызывающий код проверит состояние
	}
	return nil
}

// ListAllBookings — админская пагинация: общий count + окно по OFFSET/LIMIT.
func (p *Pool) ListAllBookings(ctx context.Context, offset, limit int) ([]domain.Booking, int64, error) {
	var total int64
	if err := p.P.QueryRow(ctx, `SELECT COUNT(1) FROM bookings`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := p.P.Query(ctx, `
		SELECT id, slot_id, user_id, status, conference_link, created_at
		FROM bookings
		ORDER BY created_at DESC
		OFFSET $1 LIMIT $2
	`, offset, limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var list []domain.Booking
	for rows.Next() {
		var b domain.Booking
		var st string
		if err := rows.Scan(&b.ID, &b.SlotID, &b.UserID, &st, &b.ConferenceLink, &b.CreatedAt); err != nil {
			return nil, 0, err
		}
		b.Status = domain.BookingStatus(st)
		list = append(list, b)
	}
	return list, total, rows.Err()
}

// ListMyFutureBookings отфильтровывает прошедшие слоты согласно ТЗ (только будущее).
func (p *Pool) ListMyFutureBookings(ctx context.Context, userID uuid.UUID, nowUTC time.Time) ([]domain.Booking, error) {
	rows, err := p.P.Query(ctx, `
		SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at
		FROM bookings b
		INNER JOIN slots s ON s.id = b.slot_id
		WHERE b.user_id = $1 AND s.start_ts >= $2
		ORDER BY s.start_ts ASC
	`, userID, nowUTC)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Booking
	for rows.Next() {
		var b domain.Booking
		var st string
		if err := rows.Scan(&b.ID, &b.SlotID, &b.UserID, &st, &b.ConferenceLink, &b.CreatedAt); err != nil {
			return nil, err
		}
		b.Status = domain.BookingStatus(st)
		list = append(list, b)
	}
	return list, rows.Err()
}
