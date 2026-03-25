//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/avito-test/room-booking/internal/config"
	"github.com/avito-test/room-booking/internal/migrate"
	"github.com/avito-test/room-booking/internal/repository/postgres"
	"github.com/avito-test/room-booking/internal/service"
	httptransport "github.com/avito-test/room-booking/internal/transport/http"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// Интеграционный сценарий из ТЗ: переговорка → расписание → бронь пользователем.
// Сборка: go test -tags=integration -run TestBookingFlow ./internal/integration/ ...
// Требуется доступная PostgreSQL (например из docker-compose) в DATABASE_URL.
func TestBookingFlow_CreateRoomScheduleAndBook(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set; skip integration")
	}
	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, dsn)
	require.NoError(t, err)
	defer pool.Close()

	cfg := config.Load()
	// go test запускает пакет из его директории (internal/integration),
	// поэтому миграции указываем относительного корня проекта.
	cfg.MigrationsPath = filepath.Clean("../../migrations")
	require.NoError(t, migrate.Up(ctx, pool.P, cfg.MigrationsPath))

	svc := service.New(pool, "test-secret-integration")
	h := httptransport.NewRouter(svc)
	ts := httptest.NewServer(h)
	defer ts.Close()

	adminTok := mustToken(t, ts.URL, "admin")
	userTok := mustToken(t, ts.URL, "user")

	roomID := mustCreateRoom(t, ts.URL, adminTok, "Integration Room")
	mustCreateSchedule(t, ts.URL, adminTok, roomID)

	// Берём завтрашний понедельник-подобный день: просто +24h от сегодня, если нет слотов — сместим дату.
	day := time.Now().UTC().Add(24 * time.Hour).Format("2006-01-02")
	slots := mustListSlots(t, ts.URL, userTok, roomID, day)
	if len(slots) == 0 {
		// Пробуем ещё через неделю, чтобы попасть в daysOfWeek=[1,2,3,4,5,6,7] ниже.
		day = time.Now().UTC().Add(8 * 24 * time.Hour).Format("2006-01-02")
		slots = mustListSlots(t, ts.URL, userTok, roomID, day)
	}
	require.NotEmpty(t, slots, "expected free slots for scheduled room")

	slotID := slots[0].ID
	mustCreateBooking(t, ts.URL, userTok, uuid.MustParse(slotID))
}

func TestBookingFlow_CancelBooking(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set; skip integration")
	}
	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, dsn)
	require.NoError(t, err)
	defer pool.Close()

	cfg := config.Load()
	cfg.MigrationsPath = filepath.Clean("../../migrations")
	require.NoError(t, migrate.Up(ctx, pool.P, cfg.MigrationsPath))

	svc := service.New(pool, "test-secret-integration-cancel")
	h := httptransport.NewRouter(svc)
	ts := httptest.NewServer(h)
	defer ts.Close()

	adminTok := mustToken(t, ts.URL, "admin")
	userTok := mustToken(t, ts.URL, "user")

	roomID := mustCreateRoom(t, ts.URL, adminTok, "Cancel Room")
	mustCreateScheduleFullWeek(t, ts.URL, adminTok, roomID)

	day := time.Now().UTC().Add(48 * time.Hour).Format("2006-01-02")
	slots := mustListSlots(t, ts.URL, userTok, roomID, day)
	require.NotEmpty(t, slots)
	bid := mustCreateBookingReturnID(t, ts.URL, userTok, uuid.MustParse(slots[0].ID))
	mustCancelBooking(t, ts.URL, userTok, bid)
	mustCancelBooking(t, ts.URL, userTok, bid) // идемпотентность
}

func mustToken(t *testing.T, base, role string) string {
	t.Helper()
	body := map[string]string{"role": role}
	b, _ := json.Marshal(body)
	res, err := http.Post(base+"/dummyLogin", "application/json", bytes.NewReader(b))
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	var out struct {
		Token string `json:"token"`
	}
	require.NoError(t, json.NewDecoder(res.Body).Decode(&out))
	return out.Token
}

func mustCreateRoom(t *testing.T, base, token, name string) uuid.UUID {
	t.Helper()
	body := map[string]any{"name": name}
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(http.MethodPost, base+"/rooms/create", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusCreated, res.StatusCode)
	var out struct {
		Room struct {
			ID string `json:"id"`
		} `json:"room"`
	}
	require.NoError(t, json.NewDecoder(res.Body).Decode(&out))
	return uuid.MustParse(out.Room.ID)
}

func mustCreateSchedule(t *testing.T, base, token string, room uuid.UUID) {
	t.Helper()
	body := map[string]any{
		"roomId":     room.String(),
		"daysOfWeek": []int{1, 2, 3, 4, 5, 6, 7},
		"startTime":  "00:00",
		"endTime":    "23:30",
	}
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(http.MethodPost, base+"/rooms/"+room.String()+"/schedule/create", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusCreated, res.StatusCode)
}

func mustCreateScheduleFullWeek(t *testing.T, base, token string, room uuid.UUID) {
	mustCreateSchedule(t, base, token, room)
}

type slotDTO struct {
	ID string `json:"id"`
}

func mustListSlots(t *testing.T, base, token string, room uuid.UUID, day string) []slotDTO {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, base+"/rooms/"+room.String()+"/slots/list?date="+day, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	var out struct {
		Slots []slotDTO `json:"slots"`
	}
	require.NoError(t, json.NewDecoder(res.Body).Decode(&out))
	return out.Slots
}

func mustCreateBooking(t *testing.T, base, token string, slotID uuid.UUID) {
	t.Helper()
	_ = mustCreateBookingReturnID(t, base, token, slotID)
}

func mustCreateBookingReturnID(t *testing.T, base, token string, slotID uuid.UUID) uuid.UUID {
	t.Helper()
	body := map[string]any{"slotId": slotID.String(), "createConferenceLink": false}
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(http.MethodPost, base+"/bookings/create", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusCreated, res.StatusCode)
	var out struct {
		Booking struct {
			ID string `json:"id"`
		} `json:"booking"`
	}
	require.NoError(t, json.NewDecoder(res.Body).Decode(&out))
	return uuid.MustParse(out.Booking.ID)
}

func mustCancelBooking(t *testing.T, base, token string, bookingID uuid.UUID) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, base+"/bookings/"+bookingID.String()+"/cancel", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
}
