package middleware

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/dreammnck/hivemind-common/wrapper"
	"github.com/gin-gonic/gin"
)

func AccessLog() gin.HandlerFunc {
	return func(c *gin.Context) {

		start := time.Now()

		c.Next()

		latency := time.Since(start)
		latencyMs := latency.Milliseconds()

		method := c.Request.Method
		path := c.FullPath()
		status := c.Writer.Status()

		meta, ok := c.Get(wrapper.CtxResponseMeta)
		if ok {
			responseMeta := meta.(wrapper.ResponseMeta)
			logAttrs := []any{
				slog.String("event", "api.request.completed"),
				slog.String("component", "access_log"),
				slog.String("http_method", method),
				slog.String("http_request_path", path),
				slog.Int("http_status", status),
				slog.String("code", string(responseMeta.Code)),
				slog.String("trace_id", responseMeta.TraceID),
				slog.Int64("latency_ms", latencyMs),
			}

			if responseMeta.Err != nil {
				logAttrs = append(logAttrs, slog.String("error", responseMeta.Err.Error()))
				slog.Error(fmt.Sprintf("api.request.completed %s", path), logAttrs...)
				return
			}

			slog.Info(fmt.Sprintf("api.request.completed %s", path), logAttrs...)
			return
		}

		// fallback (should be rare)
		slog.Warn(fmt.Sprintf("api.request.completed_no_meta %s", path),
			slog.String("event", "api.request.completed_no_meta"),
			slog.String("component", "access_log"),
			slog.String("http_method", method),
			slog.String("http_request_path", path),
			slog.Int("http_status", status),
			slog.Int64("latency_ms", latencyMs),
		)
	}
}
