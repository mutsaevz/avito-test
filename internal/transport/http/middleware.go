package httptransport

import (
	"context"
	"net/http"
	"strings"

	"github.com/avito-test/room-booking/internal/domain"
	"github.com/avito-test/room-booking/internal/service"
	"github.com/google/uuid"
)

// ctxKey — приватный тип ключей контекста, чтобы избежать коллизий с чужими пакетами.
type ctxKey int

const ctxSubject ctxKey = iota

// Subject — идентификатор и роль из JWT; прокидывается в r.Context() обработчикам.
type Subject struct {
	UserID uuid.UUID
	Role   domain.Role
}

// SubjectFromCtx достаёт субъект, установленный AuthMiddleware.
func SubjectFromCtx(ctx context.Context) (Subject, bool) {
	v := ctx.Value(ctxSubject)
	s, ok := v.(Subject)
	return s, ok
}

// AuthMiddleware проверяет заголовок Authorization: Bearer <jwt> и кладёт Subject в контекст.
func AuthMiddleware(jwtSecret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if !strings.HasPrefix(strings.ToLower(h), "bearer ") {
				writeError(w, http.StatusUnauthorized, domain.CodeUnauthorized, "missing bearer token")
				return
			}
			raw := strings.TrimSpace(h[7:])
			uid, role, err := service.ParseToken(jwtSecret, raw)
			if err != nil {
				writeError(w, http.StatusUnauthorized, domain.CodeUnauthorized, "invalid token")
				return
			}
			if role != domain.RoleAdmin && role != domain.RoleUser {
				writeError(w, http.StatusUnauthorized, domain.CodeUnauthorized, "invalid role in token")
				return
			}
			ctx := context.WithValue(r.Context(), ctxSubject, Subject{UserID: uid, Role: role})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
