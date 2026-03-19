package handlers

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/thxhix/passKeep/internal/domain/keychain"
	"github.com/thxhix/passKeep/internal/mocks"
	"github.com/thxhix/passKeep/internal/transport/http/dto"
	"github.com/thxhix/passKeep/internal/transport/http/middleware"
	"go.uber.org/zap"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

// ======================
// HELPERS
// ======================

func makeKeychainHandlers(keySvc *mocks.KeychainServiceMock) *Handlers {
	return &Handlers{
		keychainService: keySvc,
		logger:          zap.NewNop(),
	}
}

func contextWithUserID(uid int64) context.Context {
	ctx := context.Background()
	ctx = context.WithValue(ctx, middleware.CtxUserID, strconv.Itoa(int(uid)))
	return ctx
}

func performRequest(t *testing.T, handler http.HandlerFunc, method, url string, body io.Reader, userID int64) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, url, body)
	if userID != 0 {
		req = req.WithContext(contextWithUserID(userID))
	}
	rec := httptest.NewRecorder()
	handler(rec, req)
	return rec
}

func withURLParam(req *http.Request, key, value string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(key, value)
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}

func jsonBody[T any](t *testing.T, v T) io.Reader {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return bytes.NewBuffer(b)
}

func multipartBody(t *testing.T, fileField, filename string, content []byte, fields map[string]string) (*bytes.Buffer, string) {
	t.Helper()
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	if fileField != "" {
		part, err := writer.CreateFormFile(fileField, filename)
		require.NoError(t, err)
		_, err = part.Write(content)
		require.NoError(t, err)
	}
	for k, v := range fields {
		require.NoError(t, writer.WriteField(k, v))
	}
	require.NoError(t, writer.Close())
	return body, writer.FormDataContentType()
}

func decodeBody[T any](t *testing.T, r io.Reader) T {
	t.Helper()
	var v T
	err := json.NewDecoder(r).Decode(&v)
	require.NoError(t, err)
	return v
}

// ======================
// TESTS
// ======================

func TestHandlers_GetKeys(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		keySvc := new(mocks.KeychainServiceMock)
		h := makeKeychainHandlers(keySvc)

		userID := int64(1)
		keys := []*keychain.KeyRecord{
			{KeyUUID: uuid.New(), KeyType: keychain.KeyText, Title: "title1", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		}
		keySvc.On("GetKeys", mock.Anything, userID, (*keychain.KeyType)(nil)).Return(keys, nil)

		rec := performRequest(t, h.GetKeys, http.MethodGet, "/keys", nil, userID)
		require.Equal(t, http.StatusOK, rec.Code)

		resp := decodeBody[dto.GetKeysResponse](t, rec.Body)
		require.Len(t, resp.Keys, 1)
		keySvc.AssertExpectations(t)
	})

	t.Run("unauthorized", func(t *testing.T) {
		keySvc := new(mocks.KeychainServiceMock)
		h := makeKeychainHandlers(keySvc)

		rec := performRequest(t, h.GetKeys, http.MethodGet, "/keys", nil, 0)
		require.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}

func TestHandlers_GetKey(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		keySvc := new(mocks.KeychainServiceMock)
		h := makeKeychainHandlers(keySvc)

		userID := int64(1)
		keyUUID := uuid.New()
		record := &keychain.KeyRecord{
			KeyUUID: keyUUID, KeyType: keychain.KeyText, Title: "title", CreatedAt: time.Now(), UpdatedAt: time.Now(),
		}
		data := dto.AddCredentialsDTO{Title: record.Title, Login: "login", Password: "password", Site: "site", Note: "note"}
		marshalJSON, err := data.MarshalJSON()
		require.NoError(t, err)

		keySvc.On("GetKey", mock.Anything, userID, keyUUID.String()).Return(record, marshalJSON, nil)

		req := httptest.NewRequest(http.MethodGet, "/keys/"+keyUUID.String(), nil)
		req = req.WithContext(contextWithUserID(userID))
		req = withURLParam(req, "uuid", keyUUID.String())

		rec := httptest.NewRecorder()
		h.GetKey(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("not found", func(t *testing.T) {
		keySvc := new(mocks.KeychainServiceMock)
		h := makeKeychainHandlers(keySvc)

		userID := int64(1)
		keyUUID := uuid.New().String()
		keySvc.On("GetKey", mock.Anything, userID, keyUUID).Return(&keychain.KeyRecord{}, []byte{}, sql.ErrNoRows)

		req := httptest.NewRequest(http.MethodGet, "/keys/"+keyUUID, nil)
		req = req.WithContext(contextWithUserID(userID))
		req = withURLParam(req, "uuid", keyUUID)

		rec := httptest.NewRecorder()
		h.GetKey(rec, req)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestHandlers_DeleteKey(t *testing.T) {
	tests := []struct {
		name   string
		mockFn func(*mocks.KeychainServiceMock, int64, string)
		status int
	}{
		{"success", func(m *mocks.KeychainServiceMock, uid int64, uuid string) {
			m.On("DeleteKey", mock.Anything, uid, uuid).Return(nil)
		}, http.StatusNoContent},
		{"not found", func(m *mocks.KeychainServiceMock, uid int64, uuid string) {
			m.On("DeleteKey", mock.Anything, uid, uuid).Return(sql.ErrNoRows)
		}, http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keySvc := new(mocks.KeychainServiceMock)
			h := makeKeychainHandlers(keySvc)
			userID := int64(1)
			keyUUID := uuid.New().String()
			tt.mockFn(keySvc, userID, keyUUID)

			req := httptest.NewRequest(http.MethodDelete, "/keys/"+keyUUID, nil)
			req = req.WithContext(contextWithUserID(userID))
			req = withURLParam(req, "uuid", keyUUID)

			rec := httptest.NewRecorder()
			h.DeleteKey(rec, req)
			require.Equal(t, tt.status, rec.Code)
		})
	}
}

func TestHandlers_AddCredential(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		keySvc := new(mocks.KeychainServiceMock)
		h := makeKeychainHandlers(keySvc)
		userID := int64(1)

		dtoData := dto.AddCredentialsDTO{Title: "t1", Login: "l1", Password: "p1"}
		keyUUID := uuid.New().String()
		keySvc.On("AddCredential", mock.Anything, userID, mock.Anything).Return(keyUUID, nil)

		rec := performRequest(t, h.AddCredential, http.MethodPost, "/keys/credential", jsonBody(t, dtoData), userID)
		require.Equal(t, http.StatusCreated, rec.Code)
	})

	t.Run("bad request", func(t *testing.T) {
		keySvc := new(mocks.KeychainServiceMock)
		h := makeKeychainHandlers(keySvc)
		userID := int64(1)

		rec := performRequest(t, h.AddCredential, http.MethodPost, "/keys/credential", strings.NewReader(`{"title":`), userID)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestHandlers_AddCard(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		keySvc := new(mocks.KeychainServiceMock)
		h := makeKeychainHandlers(keySvc)
		userID := int64(1)

		dtoData := dto.AddCardDTO{Title: "t1", Number: "1111", ExpDate: "12/30"}
		keyUUID := uuid.New().String()
		keySvc.On("AddCard", mock.Anything, userID, mock.Anything).Return(keyUUID, nil)

		rec := performRequest(t, h.AddCard, http.MethodPost, "/keys/card", jsonBody(t, dtoData), userID)
		require.Equal(t, http.StatusCreated, rec.Code)
	})

	t.Run("bad request", func(t *testing.T) {
		keySvc := new(mocks.KeychainServiceMock)
		h := makeKeychainHandlers(keySvc)
		userID := int64(1)

		rec := performRequest(t, h.AddCard, http.MethodPost, "/keys/card", strings.NewReader(`{"title":`), userID)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestHandlers_AddText(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		keySvc := new(mocks.KeychainServiceMock)
		h := makeKeychainHandlers(keySvc)
		userID := int64(1)

		dtoData := dto.AddTextDTO{Title: "t1", Text: "hello"}
		keyUUID := uuid.New().String()
		keySvc.On("AddText", mock.Anything, userID, mock.Anything).Return(keyUUID, nil)

		rec := performRequest(t, h.AddText, http.MethodPost, "/keys/text", jsonBody(t, dtoData), userID)
		require.Equal(t, http.StatusCreated, rec.Code)
	})

	t.Run("bad request", func(t *testing.T) {
		keySvc := new(mocks.KeychainServiceMock)
		h := makeKeychainHandlers(keySvc)
		userID := int64(1)

		rec := performRequest(t, h.AddText, http.MethodPost, "/keys/text", strings.NewReader(`{"title":`), userID)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestHandlers_AddFile(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		keySvc := new(mocks.KeychainServiceMock)
		h := makeKeychainHandlers(keySvc)
		userID := int64(1)

		keyUUID := uuid.New().String()
		keySvc.On("AddFile", mock.Anything, userID, mock.Anything).Return(keyUUID, nil)

		body, contentType := multipartBody(t, "file", "test.txt", []byte("file content"), map[string]string{"title": "t1", "note": "n1"})
		req := httptest.NewRequest(http.MethodPost, "/keys/file", body)
		req.Header.Set("Content-Type", contentType)
		req = req.WithContext(contextWithUserID(userID))

		rec := httptest.NewRecorder()
		h.AddFile(rec, req)
		require.Equal(t, http.StatusCreated, rec.Code)
	})

	t.Run("file too large", func(t *testing.T) {
		keySvc := new(mocks.KeychainServiceMock)
		h := makeKeychainHandlers(keySvc)
		userID := int64(1)

		content := bytes.Repeat([]byte("a"), 11<<20)
		body, contentType := multipartBody(t, "file", "test.txt", content, nil)
		req := httptest.NewRequest(http.MethodPost, "/keys/file", body)
		req.Header.Set("Content-Type", contentType)
		req = req.WithContext(contextWithUserID(userID))

		rec := httptest.NewRecorder()
		h.AddFile(rec, req)
		require.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)
	})

	t.Run("file not found", func(t *testing.T) {
		keySvc := new(mocks.KeychainServiceMock)
		h := makeKeychainHandlers(keySvc)
		userID := int64(1)

		body, contentType := multipartBody(t, "", "", nil, map[string]string{"title": "t1"})
		req := httptest.NewRequest(http.MethodPost, "/keys/file", body)
		req.Header.Set("Content-Type", contentType)
		req = req.WithContext(contextWithUserID(userID))

		rec := httptest.NewRecorder()
		h.AddFile(rec, req)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})
}
