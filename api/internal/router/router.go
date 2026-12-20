package router

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/hiljaker/paymanesaymane/api/internal/config"
	"github.com/hiljaker/paymanesaymane/api/internal/handler"
	"github.com/hiljaker/paymanesaymane/api/internal/middleware"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/httpapi"
	"github.com/hiljaker/paymanesaymane/api/internal/service"
)

// New merakit seluruh route HTTP API. auth boleh nil hanya untuk test health.
func New(cfg config.Config, auth *service.AuthService, logger *slog.Logger) (*gin.Engine, error) {
	if logger == nil {
		logger = slog.Default()
	}

	engine := gin.New()
	if err := engine.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, fmt.Errorf("set trusted proxies: %w", err)
	}

	engine.Use(
		middleware.Recovery(),
		middleware.RequestID(),
		middleware.SecurityHeaders(),
		middleware.Logger(logger),
		middleware.CORS(cfg.AllowedOrigins),
		middleware.RequireAllowedOrigin(cfg.AllowedOrigins),
		middleware.BodyLimit(cfg.BodyLimitBytes),
	)

	engine.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "paymanesaymane-api",
		})
	})
	engine.NoRoute(func(c *gin.Context) {
		httpapi.Error(c, apperror.NotFound("Rute tidak ditemukan."))
	})

	authHandler := handler.NewAuthHandler(auth, cfg)
	limiter := middleware.NewRateLimiter()
	authRateLimit := middleware.RateLimit(limiter, cfg.AuthRateLimitPerMinute, middleware.ClientIPKey)

	v1 := engine.Group("/api/v1")
	publicAuth := v1.Group("/auth")
	publicAuth.POST("/register", authRateLimit, authHandler.Register)
	publicAuth.POST("/login", authRateLimit, authHandler.Login)
	publicAuth.POST("/password-reset/request", authRateLimit, authHandler.RequestPasswordReset)
	publicAuth.POST("/password-reset/confirm", authRateLimit, authHandler.ConfirmPasswordReset)

	protected := v1.Group("")
	protected.Use(middleware.SessionAuth(auth))
	protected.POST("/auth/logout", authHandler.Logout)
	protected.POST("/auth/change-password", authHandler.ChangePassword)
	protected.GET("/me", authHandler.Me)

	return engine, nil
}
