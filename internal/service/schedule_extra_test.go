package service

import (
	"context"
	"testing"
	"time"

	"github.com/avito-test/room-booking/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestCreateSchedule_ForbiddenForUser(t *testing.T) {
	st := newMemoryStore()
	svc := New(st, "secret")
	rid := uuid.New()
	st.rooms[rid] = domain.Room{ID: rid, Name: "r", CreatedAt: time.Now().UTC()}
	_, err := svc.CreateSchedule(context.Background(), domain.RoleUser, rid, []int{1}, "09:00", "18:00")
	require.Error(t, err)
	var ae *domain.AppError
	require.ErrorAs(t, err, &ae)
	require.Equal(t, domain.CodeForbidden, ae.Code)
}
