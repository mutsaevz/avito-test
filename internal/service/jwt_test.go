package service

import (
	"testing"
	"time"

	"github.com/avito-test/room-booking/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestJWTRoundtrip(t *testing.T) {
	secret := []byte("test-secret")
	uid := uuid.New()
	tok, err := IssueToken(secret, uid, domain.RoleUser, time.Hour)
	require.NoError(t, err)
	outUID, role, err := ParseToken(secret, tok)
	require.NoError(t, err)
	require.Equal(t, uid, outUID)
	require.Equal(t, domain.RoleUser, role)
}
