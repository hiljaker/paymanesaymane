package middleware

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/httpapi"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
)

type idempotencyWriter struct {
	gin.ResponseWriter
	status int
	body   bytes.Buffer
}

func (w *idempotencyWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *idempotencyWriter) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	w.body.Write(data)
	return w.ResponseWriter.Write(data)
}

func (w *idempotencyWriter) WriteString(value string) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	w.body.WriteString(value)
	return w.ResponseWriter.WriteString(value)
}

var idempotencyLocks sync.Map

func lockIdempotencyKey(key string) func() {
	value, _ := idempotencyLocks.LoadOrStore(key, &sync.Mutex{})
	mutex := value.(*sync.Mutex)
	mutex.Lock()
	return mutex.Unlock
}

// Idempotency menyimpan respons sukses/4xx untuk Idempotency-Key per user+endpoint.
// Replay dengan payload sama mengembalikan respons tersimpan; payload berbeda ditolak 409.
func Idempotency(store *repository.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := strings.TrimSpace(c.GetHeader("Idempotency-Key"))
		if key == "" {
			c.Next()
			return
		}
		if len(key) > 200 {
			httpapi.Error(c, apperror.BadRequest("INVALID_IDEMPOTENCY_KEY", "Idempotency-Key maksimal 200 karakter."))
			return
		}
		principal, ok := CurrentPrincipal(c)
		if !ok {
			c.Next()
			return
		}
		endpoint := c.Request.Method + " " + c.FullPath()
		if c.FullPath() == "" {
			endpoint = c.Request.Method + " " + c.Request.URL.Path
		}
		var body []byte
		if c.Request.Body != nil {
			var err error
			body, err = io.ReadAll(c.Request.Body)
			if err != nil {
				httpapi.Error(c, apperror.BadRequest("INVALID_REQUEST", "Body request tidak dapat dibaca."))
				return
			}
			c.Request.Body = io.NopCloser(bytes.NewReader(body))
		}
		sum := sha256.Sum256([]byte(endpoint + "\n" + c.Request.URL.RequestURI() + "\n" + string(body)))
		requestHash := hex.EncodeToString(sum[:])
		unlock := lockIdempotencyKey(principal.User.ID.String() + "|" + endpoint + "|" + key)
		defer unlock()

		existing, err := store.GetIdempotencyRecord(c.Request.Context(), principal.User.ID, endpoint, key)
		if err == nil {
			if existing.RequestHash != requestHash {
				httpapi.Error(c, apperror.Conflict("IDEMPOTENCY_KEY_REUSED", "Idempotency-Key sudah dipakai dengan request yang berbeda."))
				return
			}
			if existing.ResponseStatus == http.StatusNoContent || len(existing.ResponseBody) == 0 {
				c.Status(existing.ResponseStatus)
				c.Abort()
				return
			}
			c.Data(existing.ResponseStatus, "application/json; charset=utf-8", existing.ResponseBody)
			c.Abort()
			return
		}
		if !errors.Is(err, repository.ErrNotFound) {
			httpapi.Error(c, apperror.Internal(err))
			return
		}

		writer := &idempotencyWriter{ResponseWriter: c.Writer}
		c.Writer = writer
		c.Next()
		status := writer.status
		if status == 0 || status >= 500 {
			return
		}
		bodyToStore := writer.body.Bytes()
		if len(bodyToStore) == 0 {
			bodyToStore = []byte("null")
		}
		if err := store.CreateIdempotencyRecord(
			c.Request.Context(), principal.User.ID, endpoint, key, requestHash, status, bodyToStore, time.Now().UTC(),
		); err != nil {
			slog.WarnContext(c.Request.Context(), "gagal menyimpan idempotency record", "error", err)
		}
	}
}
