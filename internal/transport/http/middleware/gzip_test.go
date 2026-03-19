package middleware

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGzipMiddleware(t *testing.T) {
	// простой хендлер, который возвращает текст
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("hello world"))
	})

	t.Run("no gzip header", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()

		GzipMiddleware(handler).ServeHTTP(rec, req)

		res := rec.Result()
		defer res.Body.Close()

		// тело должно быть "hello world" без сжатия
		body, _ := io.ReadAll(res.Body)
		require.Equal(t, "hello world", string(body))
		require.Empty(t, res.Header.Get("Content-Encoding"))
	})

	t.Run("gzip header present", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Accept-Encoding", "gzip")
		rec := httptest.NewRecorder()

		GzipMiddleware(handler).ServeHTTP(rec, req)

		res := rec.Result()
		defer res.Body.Close()

		require.Equal(t, "gzip", res.Header.Get("Content-Encoding"))

		// читаем gzip тело
		gzReader, err := gzip.NewReader(res.Body)
		require.NoError(t, err)
		defer gzReader.Close()

		body, err := io.ReadAll(gzReader)
		require.NoError(t, err)
		require.Equal(t, "hello world", string(body))
	})

	t.Run("partial gzip body", func(t *testing.T) {
		// проверка что gzip.Writer корректно пишет несколько Write
		handler2 := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, err := w.Write([]byte("hello "))
			require.NoError(t, err)
			_, err = w.Write([]byte("world"))
			require.NoError(t, err)
		})
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Accept-Encoding", "gzip")
		rec := httptest.NewRecorder()

		GzipMiddleware(handler2).ServeHTTP(rec, req)

		res := rec.Result()
		defer res.Body.Close()
		require.Equal(t, "gzip", res.Header.Get("Content-Encoding"))

		gzReader, err := gzip.NewReader(res.Body)
		require.NoError(t, err)
		defer gzReader.Close()

		body, err := io.ReadAll(gzReader)
		require.NoError(t, err)
		require.Equal(t, "hello world", string(body))
	})
}
