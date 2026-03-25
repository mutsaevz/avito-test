package httptransport

import (
	"net/http"

	"github.com/avito-test/room-booking/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// NewRouter собирает HTTP-транспорт: middleware, публичные и защищённые маршруты.
func NewRouter(svc *service.Service) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	h := &Handler{Svc: svc, JWTSecret: svc.JWTSecret}

	// Публичные маршруты (без JWT).
	r.Get("/_info", h.Info)
	// Документация: спека из репозитория + Swagger UI (доп. задание / удобство проверки).
	r.Get("/openapi.yaml", h.OpenAPISpec)
	r.Get("/docs", h.SwaggerDocs)
	r.Post("/dummyLogin", h.DummyLogin)
	r.Post("/register", h.RegisterNotImplemented)
	r.Post("/login", h.LoginNotImplemented)

	// Защищённые маршруты.
	r.Group(func(pr chi.Router) {
		pr.Use(AuthMiddleware(svc.JWTSecret))
		pr.Get("/rooms/list", h.ListRooms)
		pr.Post("/rooms/create", h.CreateRoom)
		pr.Post("/rooms/{roomId}/schedule/create", h.CreateSchedule)
		pr.Get("/rooms/{roomId}/slots/list", h.ListSlots)
		pr.Post("/bookings/create", h.CreateBooking)
		pr.Get("/bookings/list", h.ListBookingsAdmin)
		pr.Get("/bookings/my", h.ListMyBookings)
		pr.Post("/bookings/{bookingId}/cancel", h.CancelBooking)
	})

	return r
}
