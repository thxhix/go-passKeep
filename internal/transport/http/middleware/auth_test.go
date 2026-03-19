package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/thxhix/passKeep/internal/domain/token"
)

type mockJWT struct {
	userID string
	err    error
}

func (m *mockJWT) ParseAccessToken(tokenStr string) (userID string, err error) {
	_ = tokenStr
	return m.userID, m.err
}

type mockErrorResponser struct {
	lastCode int
	lastErr  error
}

func (m *mockErrorResponser) PublicError(w http.ResponseWriter, code int, err error) {
	m.lastCode = code
	m.lastErr = err
	w.WriteHeader(code)
}

func (m *mockErrorResponser) InternalError(w http.ResponseWriter, err error) {
	_ = w
	_ = err
}

func TestAuthorizeMiddleware(t *testing.T) {
	nextCalled := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})

	t.Run("no authorization header", func(t *testing.T) {
		mockErr := &mockErrorResponser{}
		jwt := &mockJWT{}

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()

		Authorize(jwt, mockErr)(next).ServeHTTP(rec, req)

		require.False(t, nextCalled)
		require.Equal(t, http.StatusUnauthorized, mockErr.lastCode)
		require.Equal(t, token.ErrMissingBearerToken, mockErr.lastErr)
	})

	t.Run("invalid token", func(t *testing.T) {
		mockErr := &mockErrorResponser{}
		jwt := &mockJWT{err: errors.New("invalid")}

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer invalidtoken")
		rec := httptest.NewRecorder()
		nextCalled = false

		Authorize(jwt, mockErr)(next).ServeHTTP(rec, req)

		require.False(t, nextCalled)
		require.Equal(t, http.StatusUnauthorized, mockErr.lastCode)
		require.Equal(t, token.ErrInvalidAuthToken, mockErr.lastErr)
	})

	t.Run("valid token", func(t *testing.T) {
		mockErr := &mockErrorResponser{}
		jwt := &mockJWT{userID: "42"}

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer validtoken")
		rec := httptest.NewRecorder()
		nextCalled = false

		Authorize(jwt, mockErr)(next).ServeHTTP(rec, req)

		require.True(t, nextCalled)
		require.Equal(t, 0, mockErr.lastCode)
	})

	t.Run("GetUserIDFromCtx", func(t *testing.T) {
		// корректное значение
		ctx := context.WithValue(context.Background(), CtxUserID, "42")
		id, ok := GetUserIDFromCtx(ctx)
		require.True(t, ok)
		require.Equal(t, int64(42), id)

		// некорректное значение
		ctx = context.WithValue(context.Background(), CtxUserID, "notanumber")
		id, ok = GetUserIDFromCtx(ctx)
		require.False(t, ok)
		require.Equal(t, int64(0), id)

		// отсутствует userID в контексте
		ctx = context.Background()
		id, ok = GetUserIDFromCtx(ctx)
		require.False(t, ok)
		require.Equal(t, int64(0), id)
	})
}
