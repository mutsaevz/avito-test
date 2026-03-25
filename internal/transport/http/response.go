package httptransport

import (
	"encoding/json"
	"net/http"

	"github.com/avito-test/room-booking/internal/domain"
)

// errBody соответствует схеме ErrorResponse из OpenAPI (вложенный объект error).
type errBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	var b errBody
	b.Error.Code = code
	b.Error.Message = msg
	_ = json.NewEncoder(w).Encode(b)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// MapAppError превращает доменную ошибку в HTTP-статус (контрактные коды из api.yaml).
func MapAppError(e *domain.AppError) int {
	switch e.Code {
	case domain.CodeInvalidRequest:
		return http.StatusBadRequest
	case domain.CodeUnauthorized:
		return http.StatusUnauthorized
	case domain.CodeNotFound, domain.CodeRoomNotFound, domain.CodeSlotNotFound, domain.CodeBookingNotFound:
		return http.StatusNotFound
	case domain.CodeForbidden:
		return http.StatusForbidden
	case domain.CodeScheduleExists, domain.CodeSlotAlreadyBooked:
		return http.StatusConflict
	case domain.CodeInternal:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}
