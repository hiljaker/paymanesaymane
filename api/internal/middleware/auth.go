package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/httpapi"
	"github.com/hiljaker/paymanesaymane/api/internal/service"
)

const (
	SessionCookieName   = "pmsm_session"
	contextKeyPrincipal = "principal"
	contextKeySessionID = "session_id"
)

func SessionAuth(auth *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(SessionCookieName)
		if err != nil || token == "" {
			httpapi.Error(c, apperror.Unauthorized("Sesi tidak ditemukan."))
			return
		}
		principal, err := auth.Authenticate(c.Request.Context(), token)
		if err != nil {
			httpapi.Error(c, err)
			return
		}
		c.Set(contextKeyPrincipal, principal)
		c.Set(contextKeySessionID, principal.SessionID)
		c.Next()
	}
}

func CurrentPrincipal(c *gin.Context) (service.Principal, bool) {
	value, ok := c.Get(contextKeyPrincipal)
	if !ok {
		return service.Principal{}, false
	}
	principal, ok := value.(service.Principal)
	return principal, ok
}

func CurrentSessionID(c *gin.Context) (uuid.UUID, bool) {
	value, ok := c.Get(contextKeySessionID)
	if !ok {
		return uuid.Nil, false
	}
	sessionID, ok := value.(uuid.UUID)
	return sessionID, ok
}
