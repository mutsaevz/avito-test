// Package httptransport — транспортный слой HTTP: разбор запросов, вызов сервиса, формирование JSON.
// Здесь нет бизнес-логики: только валидация входа, авторизация (через middleware) и DTO.
package httptransport

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/avito-test/room-booking/internal/domain"
	"github.com/avito-test/room-booking/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// Handler держит ссылку на сервис и секрет JWT (для ответов, если понадобится).
type Handler struct {
	Svc       *service.Service
	JWTSecret []byte
}

func (h *Handler) Info(w http.ResponseWriter, r *http.Request) {
	// Служебная проверка инфраструктуры (GitHub Actions ждёт ответ на :8080).
	_ = r
	w.WriteHeader(http.StatusOK)
}

func (h *Handler) DummyLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, domain.CodeInvalidRequest, "invalid json")
		return
	}
	tok, err := h.Svc.DummyLogin(r.Context(), domain.Role(body.Role))
	if err != nil {
		var ae *domain.AppError
		if errors.As(err, &ae) {
			writeError(w, MapAppError(ae), ae.Code, ae.Message)
			return
		}
		writeError(w, http.StatusInternalServerError, domain.CodeInternal, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"token": tok})
}

func (h *Handler) RegisterNotImplemented(w http.ResponseWriter, r *http.Request) {
	_ = r
	writeError(w, http.StatusNotImplemented, domain.CodeInvalidRequest, "optional endpoint not implemented")
}

func (h *Handler) LoginNotImplemented(w http.ResponseWriter, r *http.Request) {
	_ = r
	writeError(w, http.StatusNotImplemented, domain.CodeInvalidRequest, "optional endpoint not implemented")
}

func (h *Handler) ListRooms(w http.ResponseWriter, r *http.Request) {
	sub, ok := SubjectFromCtx(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, domain.CodeUnauthorized, "unauthorized")
		return
	}
	list, err := h.Svc.ListRooms(r.Context(), sub.Role)
	if err != nil {
		handleSvcErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rooms": toRoomDTOs(list)})
}

func (h *Handler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	sub, ok := SubjectFromCtx(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, domain.CodeUnauthorized, "unauthorized")
		return
	}
	var body struct {
		Name        string  `json:"name"`
		Description *string `json:"description"`
		Capacity    *int32  `json:"capacity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, domain.CodeInvalidRequest, "invalid json")
		return
	}
	room, err := h.Svc.CreateRoom(r.Context(), sub.Role, body.Name, body.Description, body.Capacity)
	if err != nil {
		handleSvcErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"room": toRoomDTO(room)})
}

func (h *Handler) CreateSchedule(w http.ResponseWriter, r *http.Request) {
	sub, ok := SubjectFromCtx(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, domain.CodeUnauthorized, "unauthorized")
		return
	}
	roomID, err := uuid.Parse(chi.URLParam(r, "roomId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.CodeInvalidRequest, "invalid room id")
		return
	}
	var body struct {
		RoomID     *uuid.UUID `json:"roomId"`
		DaysOfWeek []int      `json:"daysOfWeek"`
		StartTime  string     `json:"startTime"`
		EndTime    string     `json:"endTime"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, domain.CodeInvalidRequest, "invalid json")
		return
	}
	// Если клиент дублирует roomId в теле (как в схеме Schedule), оно должно совпадать с путём.
	if body.RoomID != nil && *body.RoomID != roomID {
		writeError(w, http.StatusBadRequest, domain.CodeInvalidRequest, "roomId mismatch")
		return
	}
	sched, err := h.Svc.CreateSchedule(r.Context(), sub.Role, roomID, body.DaysOfWeek, body.StartTime, body.EndTime)
	if err != nil {
		handleSvcErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"schedule": toScheduleDTO(sched)})
}

func (h *Handler) ListSlots(w http.ResponseWriter, r *http.Request) {
	sub, ok := SubjectFromCtx(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, domain.CodeUnauthorized, "unauthorized")
		return
	}
	roomID, err := uuid.Parse(chi.URLParam(r, "roomId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.CodeInvalidRequest, "invalid room id")
		return
	}
	dateStr := r.URL.Query().Get("date")
	if dateStr == "" {
		writeError(w, http.StatusBadRequest, domain.CodeInvalidRequest, "date is required")
		return
	}
	day, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.CodeInvalidRequest, "invalid date")
		return
	}
	day = day.UTC()
	slots, err := h.Svc.ListAvailableSlotsForDate(r.Context(), sub.Role, roomID, day)
	if err != nil {
		handleSvcErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"slots": toSlotDTOs(slots)})
}

func (h *Handler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	sub, ok := SubjectFromCtx(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, domain.CodeUnauthorized, "unauthorized")
		return
	}
	var body struct {
		SlotID               uuid.UUID `json:"slotId"`
		CreateConferenceLink bool      `json:"createConferenceLink"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, domain.CodeInvalidRequest, "invalid json")
		return
	}
	b, err := h.Svc.CreateBooking(r.Context(), sub.Role, sub.UserID, body.SlotID, body.CreateConferenceLink)
	if err != nil {
		handleSvcErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"booking": toBookingDTO(b)})
}

func (h *Handler) ListBookingsAdmin(w http.ResponseWriter, r *http.Request) {
	sub, ok := SubjectFromCtx(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, domain.CodeUnauthorized, "unauthorized")
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page == 0 {
		page = 1
	}
	ps, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
	if ps == 0 {
		ps = 20
	}
	list, pag, err := h.Svc.ListBookingsAdmin(r.Context(), sub.Role, page, ps)
	if err != nil {
		handleSvcErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"bookings":   toBookingDTOs(list),
		"pagination": map[string]any{"page": pag.Page, "pageSize": pag.PageSize, "total": pag.Total},
	})
}

func (h *Handler) ListMyBookings(w http.ResponseWriter, r *http.Request) {
	sub, ok := SubjectFromCtx(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, domain.CodeUnauthorized, "unauthorized")
		return
	}
	list, err := h.Svc.ListMyBookings(r.Context(), sub.Role, sub.UserID)
	if err != nil {
		handleSvcErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bookings": toBookingDTOs(list)})
}

func (h *Handler) CancelBooking(w http.ResponseWriter, r *http.Request) {
	sub, ok := SubjectFromCtx(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, domain.CodeUnauthorized, "unauthorized")
		return
	}
	bid, err := uuid.Parse(chi.URLParam(r, "bookingId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.CodeInvalidRequest, "invalid booking id")
		return
	}
	b, err := h.Svc.CancelBooking(r.Context(), sub.Role, sub.UserID, bid)
	if err != nil {
		handleSvcErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"booking": toBookingDTO(b)})
}

func handleSvcErr(w http.ResponseWriter, err error) {
	var ae *domain.AppError
	if errors.As(err, &ae) {
		writeError(w, MapAppError(ae), ae.Code, ae.Message)
		return
	}
	writeError(w, http.StatusInternalServerError, domain.CodeInternal, "internal server error")
}

// --- DTO: приводим время к формату RFC3339 с Z для соответствия примерам OpenAPI.

func toRoomDTO(r *domain.Room) map[string]any {
	m := map[string]any{
		"id":   r.ID.String(),
		"name": r.Name,
	}
	if r.Description != nil {
		m["description"] = *r.Description
	} else {
		m["description"] = nil
	}
	if r.Capacity != nil {
		m["capacity"] = *r.Capacity
	} else {
		m["capacity"] = nil
	}
	m["createdAt"] = r.CreatedAt.UTC().Format(time.RFC3339Nano)
	return m
}

func toRoomDTOs(list []domain.Room) []any {
	out := make([]any, 0, len(list))
	for i := range list {
		out = append(out, toRoomDTO(&list[i]))
	}
	return out
}

func toScheduleDTO(s *domain.Schedule) map[string]any {
	return map[string]any{
		"id":          s.ID.String(),
		"roomId":      s.RoomID.String(),
		"daysOfWeek":  s.DaysOfWeek,
		"startTime":   s.StartTime,
		"endTime":     s.EndTime,
		"createdAt":   s.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func toSlotDTOs(list []domain.Slot) []any {
	out := make([]any, 0, len(list))
	for i := range list {
		s := &list[i]
		out = append(out, map[string]any{
			"id":     s.ID.String(),
			"roomId": s.RoomID.String(),
			"start":  s.Start.UTC().Format(time.RFC3339Nano),
			"end":    s.End.UTC().Format(time.RFC3339Nano),
		})
	}
	return out
}

func toBookingDTO(b *domain.Booking) map[string]any {
	m := map[string]any{
		"id":        b.ID.String(),
		"slotId":    b.SlotID.String(),
		"userId":    b.UserID.String(),
		"status":    string(b.Status),
		"createdAt": b.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
	if b.ConferenceLink != nil {
		m["conferenceLink"] = *b.ConferenceLink
	} else {
		m["conferenceLink"] = nil
	}
	return m
}

func toBookingDTOs(list []domain.Booking) []any {
	out := make([]any, 0, len(list))
	for i := range list {
		out = append(out, toBookingDTO(&list[i]))
	}
	return out
}
