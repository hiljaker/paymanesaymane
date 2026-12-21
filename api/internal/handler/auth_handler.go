package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/hiljaker/paymanesaymane/api/internal/config"
	"github.com/hiljaker/paymanesaymane/api/internal/middleware"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/httpapi"
	"github.com/hiljaker/paymanesaymane/api/internal/service"
)

type AuthHandler struct {
	auth   *service.AuthService
	config config.Config
}

func NewAuthHandler(auth *service.AuthService, cfg config.Config) *AuthHandler {
	return &AuthHandler{auth: auth, config: cfg}
}

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

type passwordResetRequest struct {
	Email string `json:"email"`
}

type passwordResetConfirmRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"newPassword"`
}

type userResponse struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerRequest
	if err := httpapi.DecodeJSON(c, &req); err != nil {
		httpapi.Error(c, err)
		return
	}
	user, err := h.auth.Register(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusCreated, gin.H{"user": mapUser(user)})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := httpapi.DecodeJSON(c, &req); err != nil {
		httpapi.Error(c, err)
		return
	}
	result, err := h.auth.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		httpapi.Error(c, err)
		return
	}
	setSessionCookie(c, h.config, result.Token, int(h.config.SessionTTL.Seconds()))
	httpapi.Data(c, http.StatusOK, gin.H{
		"user":      mapUser(result.User),
		"expiresAt": result.ExpiresAt,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	sessionID, ok := middleware.CurrentSessionID(c)
	if !ok {
		httpapi.Error(c, apperror.Unauthorized("Sesi tidak ditemukan."))
		return
	}
	if err := h.auth.Logout(c.Request.Context(), sessionID); err != nil {
		httpapi.Error(c, err)
		return
	}
	clearSessionCookie(c, h.config)
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) Me(c *gin.Context) {
	principal, ok := middleware.CurrentPrincipal(c)
	if !ok {
		httpapi.Error(c, apperror.Unauthorized("Sesi tidak ditemukan."))
		return
	}
	httpapi.Data(c, http.StatusOK, gin.H{"user": mapUser(principal.User)})
}

// Session reports whether the request carries a valid session without returning 401 for guests.
func (h *AuthHandler) Session(c *gin.Context) {
	token, err := c.Cookie(middleware.SessionCookieName)
	if err != nil || token == "" {
		httpapi.Data(c, http.StatusOK, gin.H{"authenticated": false, "user": nil})
		return
	}
	principal, err := h.auth.Authenticate(c.Request.Context(), token)
	if err != nil {
		httpapi.Data(c, http.StatusOK, gin.H{"authenticated": false, "user": nil})
		return
	}
	httpapi.Data(c, http.StatusOK, gin.H{"authenticated": true, "user": mapUser(principal.User)})
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	principal, ok := middleware.CurrentPrincipal(c)
	if !ok {
		httpapi.Error(c, apperror.Unauthorized("Sesi tidak ditemukan."))
		return
	}
	var req changePasswordRequest
	if err := httpapi.DecodeJSON(c, &req); err != nil {
		httpapi.Error(c, err)
		return
	}
	if err := h.auth.ChangePassword(
		c.Request.Context(),
		principal.User.ID,
		principal.SessionID,
		req.CurrentPassword,
		req.NewPassword,
	); err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusOK, gin.H{"message": "Kata sandi berhasil diperbarui."})
}

func (h *AuthHandler) RequestPasswordReset(c *gin.Context) {
	var req passwordResetRequest
	if err := httpapi.DecodeJSON(c, &req); err != nil {
		httpapi.Error(c, err)
		return
	}
	if err := h.auth.RequestPasswordReset(c.Request.Context(), req.Email); err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusOK, gin.H{
		"message": "Jika email terdaftar, tautan reset kata sandi telah dikirim.",
	})
}

func (h *AuthHandler) ConfirmPasswordReset(c *gin.Context) {
	var req passwordResetConfirmRequest
	if err := httpapi.DecodeJSON(c, &req); err != nil {
		httpapi.Error(c, err)
		return
	}
	if err := h.auth.ConfirmPasswordReset(c.Request.Context(), req.Token, req.NewPassword); err != nil {
		httpapi.Error(c, err)
		return
	}
	httpapi.Data(c, http.StatusOK, gin.H{"message": "Kata sandi berhasil diperbarui."})
}

func setSessionCookie(c *gin.Context, cfg config.Config, token string, maxAge int) {
	secure := cfg.IsProduction()
	sameSite := http.SameSiteLaxMode
	if secure {
		sameSite = http.SameSiteNoneMode
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   secure,
		SameSite: sameSite,
	})
}

func clearSessionCookie(c *gin.Context, cfg config.Config) {
	secure := cfg.IsProduction()
	sameSite := http.SameSiteLaxMode
	if secure {
		sameSite = http.SameSiteNoneMode
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		SameSite: sameSite,
	})
}

func mapUser(user service.User) userResponse {
	return userResponse{
		ID:        user.ID.String(),
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}
