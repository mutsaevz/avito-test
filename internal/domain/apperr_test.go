package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAppError_Error(t *testing.T) {
	e := &AppError{Code: CodeInvalidRequest, Message: "bad"}
	require.Equal(t, "bad", e.Error())
}
