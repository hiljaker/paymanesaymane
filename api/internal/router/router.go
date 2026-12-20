package router

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hiljaker/paymanesaymane/api/internal/config"
	"github.com/hiljaker/paymanesaymane/api/internal/handler"
	"github.com/hiljaker/paymanesaymane/api/internal/middleware"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/httpapi"
	"github.com/hiljaker/paymanesaymane/api/internal/platform/mailer"
	"github.com/hiljaker/paymanesaymane/api/internal/platform/observability"
	"github.com/hiljaker/paymanesaymane/api/internal/platform/push"
	"github.com/hiljaker/paymanesaymane/api/internal/repository"
	"github.com/hiljaker/paymanesaymane/api/internal/service"
)

// New merakit seluruh route HTTP API. store boleh nil hanya untuk test health/404.
func New(
	cfg config.Config,
	store *repository.Store,
	notifier mailer.Sender,
	logger *slog.Logger,
) (*gin.Engine, error) {
	if logger == nil {
		logger = slog.Default()
	}

	engine := gin.New()
	if err := engine.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, fmt.Errorf("set trusted proxies: %w", err)
	}

	var pool *pgxpool.Pool
	if store != nil {
		pool = store.Pool()
	}
	metrics := observability.NewMetrics(pool)

	engine.Use(
		middleware.Recovery(),
		middleware.RequestID(),
		middleware.SecurityHeaders(),
		middleware.Logger(logger),
		metrics.Middleware(),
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
	engine.GET("/readyz", func(c *gin.Context) {
		if pool == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "down",
				"checks": gin.H{"database": "down"},
			})
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "down",
				"checks": gin.H{"database": "down"},
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"checks": gin.H{"database": "up"},
		})
	})
	engine.GET("/metrics", gin.WrapH(metrics.Handler()))
	engine.NoRoute(func(c *gin.Context) {
		httpapi.Error(c, apperror.NotFound("Rute tidak ditemukan."))
	})

	authService := service.NewAuthService(
		store,
		cfg.SessionSecret,
		cfg.SessionTTL,
		cfg.AppBaseURL,
		cfg.Env,
		notifier,
	)
	budgetService := service.NewBudgetService(store)
	expenseService := service.NewExpenseService(store)
	rhythmService := service.NewRhythmService(store)
	accountService := service.NewAccountService(store)
	commitmentService := service.NewCommitmentService(store)
	goalService := service.NewGoalService(store)
	importService := service.NewImportService(store)
	pushSender := push.NewWebPushSender(cfg.VAPIDPublicKey, cfg.VAPIDPrivateKey, cfg.VAPIDSubject)
	notificationService := service.NewNotificationService(store, pushSender)

	authHandler := handler.NewAuthHandler(authService, cfg)
	budgetHandler := handler.NewBudgetHandler(budgetService)
	expenseHandler := handler.NewExpenseHandler(expenseService)
	rhythmHandler := handler.NewRhythmHandler(rhythmService)
	accountHandler := handler.NewAccountHandler(accountService, cfg)
	commitmentHandler := handler.NewCommitmentHandler(commitmentService)
	goalHandler := handler.NewGoalHandler(goalService)
	importHandler := handler.NewImportHandler(importService, cfg.ImportMaxBytes)
	notificationHandler := handler.NewNotificationHandler(notificationService)

	limiter := middleware.NewRateLimiter()
	authRateLimit := middleware.RateLimit(limiter, cfg.AuthRateLimitPerMinute, middleware.ClientIPKey)

	v1 := engine.Group("/api/v1")
	publicAuth := v1.Group("/auth")
	publicAuth.POST("/register", authRateLimit, authHandler.Register)
	publicAuth.POST("/login", authRateLimit, authHandler.Login)
	publicAuth.GET("/session", authHandler.Session)
	publicAuth.POST("/password-reset/request", authRateLimit, authHandler.RequestPasswordReset)
	publicAuth.POST("/password-reset/confirm", authRateLimit, authHandler.ConfirmPasswordReset)

	protected := v1.Group("")
	protected.Use(middleware.SessionAuth(authService))
	idempotency := middleware.Idempotency(store)
	protected.POST("/auth/logout", authHandler.Logout)
	protected.POST("/auth/change-password", authHandler.ChangePassword)
	protected.GET("/me", authHandler.Me)
	protected.DELETE("/me", accountHandler.DeleteMe)
	protected.GET("/export", accountHandler.Export)

	protected.GET("/budgets", budgetHandler.List)
	protected.POST("/budgets", budgetHandler.Create)
	protected.GET("/budgets/:budgetId", budgetHandler.Get)
	protected.GET("/budgets/:budgetId/export.csv", accountHandler.ExportBudgetCSV)
	protected.PATCH("/budgets/:budgetId", budgetHandler.Update)
	protected.DELETE("/budgets/:budgetId", budgetHandler.Delete)
	protected.POST("/budgets/:budgetId/complete", budgetHandler.Complete)
	protected.GET("/budgets/:budgetId/state", budgetHandler.State)
	protected.POST("/budgets/:budgetId/preview", budgetHandler.Preview)

	protected.GET("/budgets/:budgetId/expenses", expenseHandler.List)
	protected.POST("/budgets/:budgetId/expenses", idempotency, expenseHandler.Create)
	protected.PATCH("/expenses/:expenseId", idempotency, expenseHandler.Update)
	protected.DELETE("/expenses/:expenseId", idempotency, expenseHandler.Delete)

	protected.POST("/day-closures", idempotency, rhythmHandler.CreateClosure)
	protected.DELETE("/day-closures/:date", idempotency, rhythmHandler.DeleteClosure)
	protected.GET("/progress", rhythmHandler.Progress)

	protected.GET("/planned-items", commitmentHandler.ListItems)
	protected.POST("/planned-items", commitmentHandler.CreateItem)
	protected.GET("/planned-items/occurrences", commitmentHandler.ListOccurrences)
	protected.PATCH("/planned-items/:itemId", commitmentHandler.UpdateItem)
	protected.DELETE("/planned-items/:itemId", commitmentHandler.DeleteItem)
	protected.POST("/planned-items/:itemId/occurrences/:date/pay", idempotency, commitmentHandler.Pay)
	protected.POST("/planned-items/:itemId/occurrences/:date/skip", idempotency, commitmentHandler.Skip)
	protected.DELETE("/planned-items/:itemId/occurrences/:date/skip", idempotency, commitmentHandler.Unskip)

	protected.GET("/goals", goalHandler.List)
	protected.POST("/goals", goalHandler.Create)
	protected.PATCH("/goals/:goalId", goalHandler.Update)
	protected.DELETE("/goals/:goalId", goalHandler.Delete)
	protected.GET("/goals/:goalId/contributions", goalHandler.ListContributions)
	protected.POST("/goals/:goalId/contributions", goalHandler.CreateContribution)
	protected.DELETE("/goals/:goalId/contributions/:contributionId", goalHandler.DeleteContribution)

	protected.POST("/imports", importHandler.Upload)
	protected.GET("/imports", importHandler.List)
	protected.GET("/imports/:importId", importHandler.Get)
	protected.POST("/imports/:importId/preview", importHandler.Preview)
	protected.POST("/imports/:importId/commit", importHandler.Commit)
	protected.DELETE("/imports/:importId", importHandler.Discard)
	protected.POST("/imports/:importId/undo", importHandler.Undo)

	protected.POST("/push/subscriptions", notificationHandler.Subscribe)
	protected.DELETE("/push/subscriptions/:subscriptionId", notificationHandler.Unsubscribe)
	protected.POST("/push/test", notificationHandler.Test)
	protected.GET("/push/vapid-public-key", notificationHandler.VAPIDPublicKey)
	protected.GET("/notification-preferences", notificationHandler.GetPreferences)
	protected.PUT("/notification-preferences", notificationHandler.UpdatePreferences)

	return engine, nil
}
