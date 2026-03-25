package httptransport

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/avito-test/room-booking/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestMapAppError(t *testing.T) {
	require.Equal(t, http.StatusBadRequest, MapAppError(&domain.AppError{Code: domain.CodeInvalidRequest}))
	require.Equal(t, http.StatusUnauthorized, MapAppError(&domain.AppError{Code: domain.CodeUnauthorized}))
	require.Equal(t, http.StatusNotFound, MapAppError(&domain.AppError{Code: domain.CodeNotFound}))
	require.Equal(t, http.StatusNotFound, MapAppError(&domain.AppError{Code: domain.CodeRoomNotFound}))
	require.Equal(t, http.StatusNotFound, MapAppError(&domain.AppError{Code: domain.CodeSlotNotFound}))
	require.Equal(t, http.StatusNotFound, MapAppError(&domain.AppError{Code: domain.CodeBookingNotFound}))
	require.Equal(t, http.StatusForbidden, MapAppError(&domain.AppError{Code: domain.CodeForbidden}))
	require.Equal(t, http.StatusConflict, MapAppError(&domain.AppError{Code: domain.CodeScheduleExists}))
	require.Equal(t, http.StatusConflict, MapAppError(&domain.AppError{Code: domain.CodeSlotAlreadyBooked}))
	require.Equal(t, http.StatusInternalServerError, MapAppError(&domain.AppError{Code: domain.CodeInternal}))
	require.Equal(t, http.StatusInternalServerError, MapAppError(&domain.AppError{Code: "UNKNOWN"}))
}

func TestWriteError_JSONShape(t *testing.T) {
	rec := httptest.NewRecorder()
	writeError(rec, http.StatusTeapot, "CODE", "hello")
	require.Equal(t, http.StatusTeapot, rec.Code)
	var out struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&out))
	require.Equal(t, "CODE", out.Error.Code)
	require.Equal(t, "hello", out.Error.Message)
}

func TestWriteJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	writeJSON(rec, http.StatusAccepted, map[string]int{"x": 1})
	require.Equal(t, http.StatusAccepted, rec.Code)
	var m map[string]int
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&m))
	require.Equal(t, 1, m["x"])
}
