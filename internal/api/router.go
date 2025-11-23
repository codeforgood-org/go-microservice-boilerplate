package api

import (
	"github.com/codeforgood-org/go-microservice-boilerplate/internal/api/handlers"
	"github.com/codeforgood-org/go-microservice-boilerplate/internal/config"
	"github.com/codeforgood-org/go-microservice-boilerplate/internal/domain/service"
	"github.com/codeforgood-org/go-microservice-boilerplate/internal/infrastructure/database"
	"github.com/codeforgood-org/go-microservice-boilerplate/internal/middleware"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"go.uber.org/zap"
)

// NewRouter creates a new HTTP router with all middleware and routes
func NewRouter(cfg *config.Config, logger *zap.Logger, db *sqlx.DB) *gin.Engine {
	// Set Gin mode based on environment
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Global middleware
	router.Use(gin.Recovery())
	router.Use(middleware.RequestID())
	router.Use(middleware.CORS())
	router.Use(middleware.Logger(logger))
	router.Use(middleware.Metrics())

	// Add OpenTelemetry tracing middleware if enabled
	if cfg.Tracing.Enabled {
		router.Use(otelgin.Middleware(cfg.Tracing.ServiceName))
	}

	// Initialize repositories
	userRepo := database.NewUserRepository(db)

	// Initialize services
	userService := service.NewUserService(userRepo, logger)

	// Initialize handlers
	healthHandler := handlers.NewHealthHandler(db, logger)
	userHandler := handlers.NewUserHandler(userService, logger)

	// Health check routes
	router.GET("/health", healthHandler.Health)
	router.GET("/ready", healthHandler.Ready)

	// Metrics endpoint for Prometheus
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		users := v1.Group("/users")
		{
			users.POST("", userHandler.CreateUser)
			users.GET("", userHandler.ListUsers)
			users.GET("/:id", userHandler.GetUser)
			users.PUT("/:id", userHandler.UpdateUser)
			users.DELETE("/:id", userHandler.DeleteUser)
		}
	}

	return router
}
