package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
)

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"requestId"`
}

func Data(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"data": data})
}

func Error(c *gin.Context, err error) {
	var appErr *apperror.Error
	if !errors.As(err, &appErr) {
		appErr = apperror.Internal(err)
	}
	requestID := c.GetString("request_id")
	if appErr.Status >= http.StatusInternalServerError {
		slog.ErrorContext(c.Request.Context(),
			"request gagal",
			"code", appErr.Code,
			"error", appErr,
			"request_id", requestID,
		)
	}
	c.AbortWithStatusJSON(appErr.Status, errorEnvelope{
		Error: errorBody{
			Code:      appErr.Code,
			Message:   appErr.Message,
			RequestID: requestID,
		},
	})
}

func DecodeJSON(c *gin.Context, dst any) error {
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return apperror.TooLarge("PAYLOAD_TOO_LARGE", "Ukuran body terlalu besar.")
		}
		if errors.Is(err, io.EOF) {
			return apperror.BadRequest("INVALID_REQUEST", "Body JSON wajib diisi.")
		}
		return apperror.BadRequest("INVALID_REQUEST", "Body JSON tidak valid.")
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return apperror.BadRequest("INVALID_REQUEST", "Body hanya boleh berisi satu objek JSON.")
	}
	return nil
}
