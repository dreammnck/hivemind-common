package app

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/dreammnck/hivemind-common/serror"

	"github.com/gin-gonic/gin"
)

type Writer struct {
	gin.ResponseWriter
	ctx        context.Context
	statusCode int
	meta       map[string]string
}

func newWriter(w gin.ResponseWriter, meta map[string]string) *Writer {
	return newWriterWithContext(w, context.Background(), meta)
}

func newWriterWithContext(w gin.ResponseWriter, ctx context.Context, meta map[string]string) *Writer {
	if ctx == nil {
		ctx = context.Background()
	}
	return &Writer{ResponseWriter: w, ctx: ctx, statusCode: http.StatusOK, meta: meta}
}

func (w *Writer) Write(b []byte) (int, error) {
	ctx := w.ctx
	if ctx == nil {
		ctx = context.Background()
	}

	if w.statusCode == 0 {
		w.statusCode = http.StatusOK
	}

	if w.statusCode != http.StatusOK {
		var resp Response[any]
		if err := json.Unmarshal(b, &resp); err != nil {
			slog.DebugContext(ctx, "response json decode failed", slog.Any("error", err))
		}

		if (resp.Code == "" || resp.Code == CodeSuccess) && resp.Message == "" && resp.Data == nil {
			slog.WarnContext(ctx, "response not standard")
		}

		origMessage := string(resp.Message)
		msg, attrs := serror.DecodeMessage(origMessage)

		attrs = append(attrs, slog.Int("status-code", w.statusCode))
		for k, v := range w.meta {
			attrs = append(attrs, slog.String(k, v))
		}
		if resp.Code != "" && resp.Code != CodeSuccess {
			attrs = append(attrs, slog.String("code", string(resp.Code)))
		}

		level := logLevelFromStatus(w.statusCode)
		slog.LogAttrs(ctx, level, msg, attrs...)

		if origMessage != msg {
			var out bytes.Buffer
			json.HTMLEscape(&out, []byte(origMessage))
			b = bytes.Replace(b, out.Bytes(), []byte(msg), 1)
		}
	}
	return w.ResponseWriter.Write(b)
}

func (w *Writer) WriteHeader(statusCode int) {
	w.statusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

func logLevelFromStatus(statusCode int) slog.Level {
	if statusCode >= http.StatusInternalServerError {
		return slog.LevelError
	}
	if statusCode >= http.StatusBadRequest {
		return slog.LevelWarn
	}
	return slog.LevelInfo
}

func AutoLoggingMiddleware(c *gin.Context) {
	meta := map[string]string{}
	if ref, ok := c.Request.Context().Value(refIDKey).(string); ok {
		meta[string(refIDKey)] = ref
	}

	c.Writer = newWriterWithContext(c.Writer, c.Request.Context(), meta)
	c.Next()
}
