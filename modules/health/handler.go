package health

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	goredis "github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/ynvara/veltris-service/internal/response"
)

type handler struct {
	appName string
	appEnv  string
	db      *gorm.DB
	rdb     *goredis.Client
}

type healthResponse struct {
	Status   string         `json:"status"`
	App      string         `json:"app"`
	Env      string         `json:"env"`
	Database databaseHealth `json:"database"`
	Redis    redisHealth    `json:"redis"`
}

type databaseHealth struct {
	Status    string       `json:"status"`
	LatencyMs float64      `json:"latency_ms,omitempty"`
	Error     string       `json:"error,omitempty"`
	Pool      *dbPoolStats `json:"pool,omitempty"`
}

type dbPoolStats struct {
	MaxOpenConnections int    `json:"max_open_connections"`
	OpenConnections    int    `json:"open_connections"`
	InUse              int    `json:"in_use"`
	Idle               int    `json:"idle"`
	WaitCount          int64  `json:"wait_count"`
	WaitDuration       string `json:"wait_duration"`
}

type redisHealth struct {
	Status    string          `json:"status"`
	LatencyMs float64         `json:"latency_ms,omitempty"`
	Error     string          `json:"error,omitempty"`
	Pool      *redisPoolStats `json:"pool,omitempty"`
}

type redisPoolStats struct {
	Hits       uint32 `json:"hits"`
	Misses     uint32 `json:"misses"`
	Timeouts   uint32 `json:"timeouts"`
	TotalConns uint32 `json:"total_conns"`
	IdleConns  uint32 `json:"idle_conns"`
	StaleConns uint32 `json:"stale_conns"`
}

// @Summary Health check
// @Description Check database and Redis connectivity and pool status
// @Tags Health
// @Produce json
// @Success 200 {object} response.Body{data=healthResponse}
// @Failure 503 {object} response.Body{detail=healthResponse}
// @Router /health [get]
func (h *handler) check(c *echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 2*time.Second)
	defer cancel()

	dbHealth, dbOK := h.checkDatabase(ctx)
	rdbHealth, rdbOK := h.checkRedis(ctx)

	data := healthResponse{
		Status:   "ok",
		App:      h.appName,
		Env:      h.appEnv,
		Database: dbHealth,
		Redis:    rdbHealth,
	}

	if !dbOK || !rdbOK {
		data.Status = "degraded"
		return response.Error(c, http.StatusServiceUnavailable, "service degraded", data)
	}

	return response.OK(c, "all systems operational", data)
}

func (h *handler) checkDatabase(ctx context.Context) (databaseHealth, bool) {
	if h.db == nil {
		return databaseHealth{Status: "not_configured"}, true
	}

	sqlDB, err := h.db.DB()
	if err != nil {
		return databaseHealth{Status: "down", Error: err.Error()}, false
	}

	start := time.Now()
	if err := sqlDB.PingContext(ctx); err != nil {
		return databaseHealth{
			Status:    "down",
			LatencyMs: float64(time.Since(start).Microseconds()) / 1000.0,
			Error:     err.Error(),
		}, false
	}

	stats := sqlDB.Stats()
	return databaseHealth{
		Status:    "up",
		LatencyMs: float64(time.Since(start).Microseconds()) / 1000.0,
		Pool: &dbPoolStats{
			MaxOpenConnections: stats.MaxOpenConnections,
			OpenConnections:    stats.OpenConnections,
			InUse:              stats.InUse,
			Idle:               stats.Idle,
			WaitCount:          stats.WaitCount,
			WaitDuration:       stats.WaitDuration.String(),
		},
	}, true
}

func (h *handler) checkRedis(ctx context.Context) (redisHealth, bool) {
	if h.rdb == nil {
		return redisHealth{Status: "not_configured"}, true
	}

	start := time.Now()
	if err := h.rdb.Ping(ctx).Err(); err != nil {
		return redisHealth{
			Status:    "down",
			LatencyMs: float64(time.Since(start).Microseconds()) / 1000.0,
			Error:     err.Error(),
		}, false
	}

	stats := h.rdb.PoolStats()
	return redisHealth{
		Status:    "up",
		LatencyMs: float64(time.Since(start).Microseconds()) / 1000.0,
		Pool: &redisPoolStats{
			Hits:       stats.Hits,
			Misses:     stats.Misses,
			Timeouts:   stats.Timeouts,
			TotalConns: stats.TotalConns,
			IdleConns:  stats.IdleConns,
			StaleConns: stats.StaleConns,
		},
	}, true
}
