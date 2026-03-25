// Package domain содержит сущности и чистые функции предметной области без зависимостей от БД и HTTP.
// Такой слой удобно тестировать и переиспользовать из сервисного слоя.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// Role — роль пользователя в системе (совпадает с enum в OpenAPI).
type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

// BookingStatus — статус брони.
type BookingStatus string

const (
	BookingActive    BookingStatus = "active"
	BookingCancelled BookingStatus = "cancelled"
)

// Room — переговорка.
type Room struct {
	ID          uuid.UUID
	Name        string
	Description *string
	Capacity    *int32
	CreatedAt   time.Time
}

// Schedule — неизменяемое после создания правило доступности переговорки.
type Schedule struct {
	ID          uuid.UUID
	RoomID      uuid.UUID
	DaysOfWeek  []int
	StartTime   string // "HH:MM" в UTC
	EndTime     string // "HH:MM" в UTC
	CreatedAt   time.Time
}

// Slot — 30-минутный интервал; ID стабилен (генерируется детерминированно, см. SlotIDFor).
type Slot struct {
	ID      uuid.UUID
	RoomID  uuid.UUID
	Start   time.Time
	End     time.Time
}

// Booking — связь пользователя со слотом.
type Booking struct {
	ID             uuid.UUID
	SlotID         uuid.UUID
	UserID         uuid.UUID
	Status         BookingStatus
	ConferenceLink *string
	CreatedAt      time.Time
}

// Pagination — метаданные постраничной выдачи для админского списка броней.
type Pagination struct {
	Page     int
	PageSize int
	Total    int64
}
