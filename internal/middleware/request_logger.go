package middleware

import (
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"
	echomw "github.com/labstack/echo/v5/middleware"
)

// RequestLogger returns an Echo middleware that logs HTTP requests using the provided slog.Logger.
func RequestLogger(log *slog.Logger) echo.MiddlewareFunc {
	return echomw.RequestLoggerWithConfig(echomw.RequestLoggerConfig{
		LogMethod:    true,
		LogURI:       true,
		LogStatus:    true,
		LogLatency:   true,
		LogRemoteIP:  true,
		LogRequestID: true,
		HandleError:  true,
		LogValuesFunc: func(_ *echo.Context, v echomw.RequestLoggerValues) error {
			args := []any{
				"request_id", v.RequestID,
				"method", v.Method,
				"uri", v.URI,
				"status", v.Status,
				"latency", v.Latency,
				"remote_ip", v.RemoteIP,
			}

			switch {
			case v.Error != nil:
				args = append(args, "error", v.Error)
				log.Error("HTTP request failed", args...)
			case v.Status >= http.StatusInternalServerError:
				log.Error("HTTP request", args...)
			case v.Status >= http.StatusBadRequest:
				log.Warn("HTTP request", args...)
			default:
				log.Info("HTTP request", args...)
			}

			return nil
		},
	})
}
