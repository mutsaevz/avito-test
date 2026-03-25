package httptransport

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/avito-test/room-booking/internal/domain"
	"github.com/avito-test/room-booking/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestRouter_InfoOK(t *testing.T) {
	svc := service.New(noopStore{}, "secret")
	h := NewRouter(svc)
	srv := httptest.NewServer(h)
	defer srv.Close()
	res, err := http.Get(srv.URL + "/_info")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
}

func TestRouter_DummyLogin(t *testing.T) {
	svc := service.New(noopStore{}, "secret")
	h := NewRouter(svc)
	srv := httptest.NewServer(h)
	defer srv.Close()
	body := map[string]string{"role": "user"}
	b, _ := json.Marshal(body)
	res, err := http.Post(srv.URL+"/dummyLogin", "application/json", bytes.NewReader(b))
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
}

func TestRouter_CreateRoomWithAdminToken(t *testing.T) {
	svc := service.New(service.NewMemoryStoreForTest(), "secret")
	h := NewRouter(svc)
	srv := httptest.NewServer(h)
	defer srv.Close()

	res, err := http.Post(srv.URL+"/dummyLogin", "application/json", bytes.NewBufferString(`{"role":"admin"}`))
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	var login struct {
		Token string `json:"token"`
	}
	require.NoError(t, json.NewDecoder(res.Body).Decode(&login))

	req, err := http.NewRequest(http.MethodPost, srv.URL+"/rooms/create", bytes.NewBufferString(`{"name":"Swagger QA"}`))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+login.Token)
	res2, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res2.Body.Close()
	require.Equal(t, http.StatusCreated, res2.StatusCode)
}

func TestRouter_OpenAPIAndSwaggerDocs(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
	t.Setenv("OPENAPI_PATH", filepath.Join(repoRoot, "api.yaml"))

	svc := service.New(noopStore{}, "secret")
	h := NewRouter(svc)
	srv := httptest.NewServer(h)
	defer srv.Close()

	res, err := http.Get(srv.URL + "/openapi.yaml")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Equal(t, "application/yaml; charset=utf-8", res.Header.Get("Content-Type"))

	res2, err := http.Get(srv.URL + "/docs")
	require.NoError(t, err)
	defer res2.Body.Close()
	require.Equal(t, http.StatusOK, res2.StatusCode)
	require.Contains(t, res2.Header.Get("Content-Type"), "text/html")
}

func TestRouter_AuthRequired(t *testing.T) {
	svc := service.New(noopStore{}, "secret")
	h := NewRouter(svc)
	srv := httptest.NewServer(h)
	defer srv.Close()
	res, err := http.Get(srv.URL + "/rooms/list")
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusUnauthorized, res.StatusCode)
}

// noopStore реализует Store пустыми методами — достаточно для проверки маршрутизации и auth middleware.
type noopStore struct{}

func (noopStore) CreateRoom(ctx context.Context, r *domain.Room) error { return nil }
func (noopStore) ListRooms(ctx context.Context) ([]domain.Room, error) {
	return nil, nil
}
func (noopStore) GetRoomByID(ctx context.Context, id uuid.UUID) (*domain.Room, error) {
	return nil, nil
}
func (noopStore) CreateSchedule(ctx context.Context, s *domain.Schedule) error { return nil }
func (noopStore) GetScheduleByRoomID(ctx context.Context, roomID uuid.UUID) (*domain.Schedule, error) {
	return nil, nil
}
func (noopStore) ScheduleExists(ctx context.Context, roomID uuid.UUID) (bool, error) {
	return false, nil
}
func (noopStore) EnsureSlot(ctx context.Context, s domain.Slot) error { return nil }
func (noopStore) GetSlotByID(ctx context.Context, id uuid.UUID) (*domain.Slot, error) {
	return nil, nil
}
func (noopStore) ListAvailableSlots(ctx context.Context, roomID uuid.UUID, dayStart time.Time) ([]domain.Slot, error) {
	return nil, nil
}
func (noopStore) CreateBooking(ctx context.Context, b *domain.Booking) error { return nil }
func (noopStore) GetBookingByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	return nil, nil
}
func (noopStore) SetBookingCancelled(ctx context.Context, id uuid.UUID) error { return nil }
func (noopStore) ListAllBookings(ctx context.Context, offset, limit int) ([]domain.Booking, int64, error) {
	return nil, 0, nil
}
func (noopStore) ListMyFutureBookings(ctx context.Context, userID uuid.UUID, nowUTC time.Time) ([]domain.Booking, error) {
	return nil, nil
}
