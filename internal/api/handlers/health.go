package handlers

import (
	"net/http"
	"time"

	"github.com/codeforgood-org/go-microservice-boilerplate/internal/infrastructure/database"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

// HealthHandler handles health check requests
type HealthHandler struct {
	db     *sqlx.DB
	logger *zap.Logger
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(db *sqlx.DB, logger *zap.Logger) *HealthHandler {
	return &HealthHandler{
		db:     db,
		logger: logger,
	}
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string            `json:"status"`
	Timestamp time.Time         `json:"timestamp"`
	Checks    map[string]string `json:"checks,omitempty"`
}

// Health returns basic health status (liveness probe)
func (h *HealthHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now(),
	})
}

// Ready returns readiness status including dependencies (readiness probe)
func (h *HealthHandler) Ready(c *gin.Context) {
	checks := make(map[string]string)
	status := http.StatusOK
	overallStatus := "ready"

	// Check database connectivity
	if err := database.HealthCheck(h.db); err != nil {
		checks["database"] = "unhealthy: " + err.Error()
		status = http.StatusServiceUnavailable
		overallStatus = "not ready"
		h.logger.Error("Database health check failed", zap.Error(err))
	} else {
		checks["database"] = "healthy"
	}

	c.JSON(status, HealthResponse{
		Status:    overallStatus,
		Timestamp: time.Now(),
		Checks:    checks,
	})
}
