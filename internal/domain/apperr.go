package domain

// AppError — типизированная ошибка уровня приложения с кодом из контракта API.
// Транспортный слой мапит её в HTTP-статус и JSON ErrorResponse.
type AppError struct {
	Code    string
	Message string
}

func (e *AppError) Error() string {
	return e.Message
}

// Стандартные коды ошибок (как в api.yaml components.schemas.ErrorResponse).
const (
	CodeInvalidRequest     = "INVALID_REQUEST"
	CodeUnauthorized       = "UNAUTHORIZED"
	CodeNotFound           = "NOT_FOUND"
	CodeRoomNotFound       = "ROOM_NOT_FOUND"
	CodeSlotNotFound       = "SLOT_NOT_FOUND"
	CodeSlotAlreadyBooked  = "SLOT_ALREADY_BOOKED"
	CodeBookingNotFound    = "BOOKING_NOT_FOUND"
	CodeForbidden          = "FORBIDDEN"
	CodeScheduleExists     = "SCHEDULE_EXISTS"
	CodeInternal           = "INTERNAL_ERROR"
)
