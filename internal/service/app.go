package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/avito-test/room-booking/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

// Service — прикладной слой: оркестрирует вызовы Store и чистую доменную логику.
type Service struct {
	Store     Store
	JWTSecret []byte
}

// New создаёт сервис с минимальным набором зависимостей: Store и JWT секрет.
func New(store Store, jwtSecret string) *Service {
	return &Service{Store: store, JWTSecret: []byte(jwtSecret)}
}

func isUniqueViolation(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23505"
}

// --- Auth ---

// DummyLogin выдаёт JWT для фиксированного пользователя выбранной роли.
func (s *Service) DummyLogin(ctx context.Context, role domain.Role) (token string, err error) {
	_ = ctx
	var uid uuid.UUID
	switch role {
	case domain.RoleAdmin:
		uid = DummyAdminUserID
	case domain.RoleUser:
		uid = DummyRegularID
	default:
		return "", &domain.AppError{Code: domain.CodeInvalidRequest, Message: "invalid role"}
	}
	return IssueToken(s.JWTSecret, uid, role, 24*time.Hour)
}

// --- Rooms ---

func (s *Service) CreateRoom(ctx context.Context, actor domain.Role, name string, desc *string, cap *int32) (*domain.Room, error) {
	if actor != domain.RoleAdmin {
		return nil, &domain.AppError{Code: domain.CodeForbidden, Message: "admin only"}
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, &domain.AppError{Code: domain.CodeInvalidRequest, Message: "name required"}
	}
	now := time.Now().UTC()
	r := &domain.Room{
		ID:          uuid.New(),
		Name:        name,
		Description: desc,
		Capacity:    cap,
		CreatedAt:   now,
	}
	if err := s.Store.CreateRoom(ctx, r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) ListRooms(ctx context.Context, actor domain.Role) ([]domain.Room, error) {
	if actor != domain.RoleAdmin && actor != domain.RoleUser {
		return nil, &domain.AppError{Code: domain.CodeUnauthorized, Message: "unauthorized"}
	}
	return s.Store.ListRooms(ctx)
}

// --- Schedules ---

func validateDaysOfWeek(days []int) error {
	if len(days) == 0 {
		return &domain.AppError{Code: domain.CodeInvalidRequest, Message: "daysOfWeek required"}
	}
	for _, d := range days {
		if d < 1 || d > 7 {
			return &domain.AppError{Code: domain.CodeInvalidRequest, Message: "daysOfWeek must be 1-7"}
		}
	}
	return nil
}

// CreateSchedule создаёт единственное расписание на переговорку (идемпотентность по ошибке 409).
func (s *Service) CreateSchedule(ctx context.Context, actor domain.Role, roomID uuid.UUID, days []int, startHHMM, endHHMM string) (*domain.Schedule, error) {
	if actor != domain.RoleAdmin {
		return nil, &domain.AppError{Code: domain.CodeForbidden, Message: "admin only"}
	}
	if err := validateDaysOfWeek(days); err != nil {
		return nil, err
	}
	room, err := s.Store.GetRoomByID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, &domain.AppError{Code: domain.CodeRoomNotFound, Message: "room not found"}
	}
	exists, err := s.Store.ScheduleExists(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, &domain.AppError{Code: domain.CodeScheduleExists, Message: "schedule for this room already exists and cannot be changed"}
	}
	// Проверяем, что временное окно внутри суток и конец после начала (слоты по 30 минут).
	probe := time.Date(2020, 1, 6, 0, 0, 0, 0, time.UTC) // понедельник
	open, err := domain.ParseHHMM(probe, startHHMM)
	if err != nil {
		return nil, &domain.AppError{Code: domain.CodeInvalidRequest, Message: "invalid startTime"}
	}
	close, err := domain.ParseHHMM(probe, endHHMM)
	if err != nil {
		return nil, &domain.AppError{Code: domain.CodeInvalidRequest, Message: "invalid endTime"}
	}
	if !close.After(open) {
		return nil, &domain.AppError{Code: domain.CodeInvalidRequest, Message: "endTime must be after startTime"}
	}
	_, err = domain.GenerateDaySlots(probe, days, startHHMM, endHHMM)
	if err != nil {
		return nil, &domain.AppError{Code: domain.CodeInvalidRequest, Message: err.Error()}
	}

	sched := &domain.Schedule{
		ID:         uuid.New(),
		RoomID:     roomID,
		DaysOfWeek: days,
		StartTime:  startHHMM,
		EndTime:    endHHMM,
		CreatedAt:  time.Now().UTC(),
	}
	if err := s.Store.CreateSchedule(ctx, sched); err != nil {
		if isUniqueViolation(err) {
			return nil, &domain.AppError{Code: domain.CodeScheduleExists, Message: "schedule for this room already exists and cannot be changed"}
		}
		return nil, err
	}
	return sched, nil
}

// --- Slots ---

// ListAvailableSlotsForDate возвращает свободные слоты: материализует интервалы в таблице slots при первом обращении.
func (s *Service) ListAvailableSlotsForDate(ctx context.Context, actor domain.Role, roomID uuid.UUID, dayUTC time.Time) ([]domain.Slot, error) {
	if actor != domain.RoleAdmin && actor != domain.RoleUser {
		return nil, &domain.AppError{Code: domain.CodeUnauthorized, Message: "unauthorized"}
	}
	room, err := s.Store.GetRoomByID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, &domain.AppError{Code: domain.CodeRoomNotFound, Message: "room not found"}
	}
	sched, err := s.Store.GetScheduleByRoomID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if sched == nil {
		return []domain.Slot{}, nil
	}
	dayStart := time.Date(dayUTC.UTC().Year(), dayUTC.UTC().Month(), dayUTC.UTC().Day(), 0, 0, 0, 0, time.UTC)
	templates, err := domain.GenerateDaySlots(dayStart, sched.DaysOfWeek, sched.StartTime, sched.EndTime)
	if err != nil {
		return nil, &domain.AppError{Code: domain.CodeInvalidRequest, Message: err.Error()}
	}
	for _, t := range templates {
		id := domain.SlotIDFor(roomID, t.Start)
		slot := domain.Slot{ID: id, RoomID: roomID, Start: t.Start, End: t.End}
		if err := s.Store.EnsureSlot(ctx, slot); err != nil {
			return nil, err
		}
	}
	return s.Store.ListAvailableSlots(ctx, roomID, dayStart)
}

// --- Bookings ---

func (s *Service) CreateBooking(ctx context.Context, actor domain.Role, userID uuid.UUID, slotID uuid.UUID, wantConference bool) (*domain.Booking, error) {
	if actor != domain.RoleUser {
		return nil, &domain.AppError{Code: domain.CodeForbidden, Message: "booking allowed for user role only"}
	}
	slot, err := s.Store.GetSlotByID(ctx, slotID)
	if err != nil {
		return nil, err
	}
	if slot == nil {
		return nil, &domain.AppError{Code: domain.CodeSlotNotFound, Message: "slot not found"}
	}
	// По OpenAPI: start < now → 400. Граница «ровно сейчас» не считается прошлым.
	now := time.Now().UTC()
	if slot.Start.Before(now) {
		return nil, &domain.AppError{Code: domain.CodeInvalidRequest, Message: "slot is in the past"}
	}

	var conf *string
	if wantConference {
		link := "https://conference.example.test/room/demo"
		conf = &link
	}

	b := &domain.Booking{
		ID:             uuid.New(),
		SlotID:         slotID,
		UserID:         userID,
		Status:         domain.BookingActive,
		ConferenceLink: conf,
		CreatedAt:      time.Now().UTC(),
	}
	if err := s.Store.CreateBooking(ctx, b); err != nil {
		if isUniqueViolation(err) {
			return nil, &domain.AppError{Code: domain.CodeSlotAlreadyBooked, Message: "slot is already booked"}
		}
		return nil, err
	}
	return b, nil
}

func (s *Service) ListBookingsAdmin(ctx context.Context, actor domain.Role, page, pageSize int) ([]domain.Booking, domain.Pagination, error) {
	if actor != domain.RoleAdmin {
		return nil, domain.Pagination{}, &domain.AppError{Code: domain.CodeForbidden, Message: "admin only"}
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize
	list, total, err := s.Store.ListAllBookings(ctx, offset, pageSize)
	if err != nil {
		return nil, domain.Pagination{}, err
	}
	return list, domain.Pagination{Page: page, PageSize: pageSize, Total: total}, nil
}

func (s *Service) ListMyBookings(ctx context.Context, actor domain.Role, userID uuid.UUID) ([]domain.Booking, error) {
	if actor != domain.RoleUser {
		return nil, &domain.AppError{Code: domain.CodeForbidden, Message: "user only"}
	}
	return s.Store.ListMyFutureBookings(ctx, userID, time.Now().UTC())
}

// CancelBooking идемпотентно отменяет бронь владельца.
func (s *Service) CancelBooking(ctx context.Context, actor domain.Role, userID uuid.UUID, bookingID uuid.UUID) (*domain.Booking, error) {
	if actor != domain.RoleUser {
		return nil, &domain.AppError{Code: domain.CodeForbidden, Message: "user only"}
	}
	b, err := s.Store.GetBookingByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, &domain.AppError{Code: domain.CodeBookingNotFound, Message: "booking not found"}
	}
	if b.UserID != userID {
		return nil, &domain.AppError{Code: domain.CodeForbidden, Message: "cannot cancel another user's booking"}
	}
	if b.Status == domain.BookingCancelled {
		return b, nil
	}
	if err := s.Store.SetBookingCancelled(ctx, bookingID); err != nil {
		return nil, err
	}
	b.Status = domain.BookingCancelled
	return b, nil
}
