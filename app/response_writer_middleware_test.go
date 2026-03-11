package app

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/dreammnck/hivemind-common/serror"
	"github.com/gin-gonic/gin"
)

func withTestLogger(t *testing.T, level slog.Level) *bytes.Buffer {
	t.Helper()
	defaultLogger := slog.Default()
	t.Cleanup(func() { slog.SetDefault(defaultLogger) })

	buf := bytes.NewBuffer([]byte{})
	l := slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(l)
	return buf
}

func runGinRequest(t *testing.T, method, path string, handler gin.HandlerFunc, headers map[string]string, middleware ...gin.HandlerFunc) (*httptest.ResponseRecorder, []byte) {
	t.Helper()

	gin.SetMode(gin.TestMode)

	r := gin.New()
	if len(middleware) > 0 {
		r.Use(middleware...)
	}
	r.Handle(method, path, handler)

	req := httptest.NewRequest(method, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w, w.Body.Bytes()
}

func TestWriter(t *testing.T) {
	t.Run("response json decode fail logs debug", func(t *testing.T) {
		buf := withTestLogger(t, slog.LevelDebug)

		_, _ = runGinRequest(t,
			http.MethodPost,
			"/api",
			func(c *gin.Context) {
				// This is valid JSON (a string), but unmarshalling into Response should fail.
				c.JSON(http.StatusInternalServerError, "\\")
			},
			map[string]string{"X-REF-ID": "12345"},
			RefIDMiddleware("X-REF-ID"),
			AutoLoggingMiddleware,
		)

		if !bytes.Contains(buf.Bytes(), []byte(`level=DEBUG`)) || !bytes.Contains(buf.Bytes(), []byte("response json decode failed")) {
			t.Errorf("expected DEBUG log for decode failure, got\n%q\n", buf.Bytes())
		}
	})

	t.Run("response not standard logs warn", func(t *testing.T) {
		buf := withTestLogger(t, slog.LevelDebug)

		_, _ = runGinRequest(t,
			http.MethodPost,
			"/api",
			func(c *gin.Context) {
				// Status is non-200 so Writer will inspect body.
				// This matches Writer's 'not standard' condition.
				c.JSON(http.StatusInternalServerError, Response[any]{Code: CodeSuccess})
			},
			map[string]string{"X-REF-ID": "12345"},
			RefIDMiddleware("X-REF-ID"),
			AutoLoggingMiddleware,
		)

		if !bytes.Contains(buf.Bytes(), []byte(`level=WARN`)) || !bytes.Contains(buf.Bytes(), []byte("response not standard")) {
			t.Errorf("expected WARN log for non-standard response, got\n%q\n", buf.Bytes())
		}
	})

	t.Run("log include meta data, refID", func(t *testing.T) {
		buf := withTestLogger(t, slog.LevelInfo)
		_, _ = runGinRequest(t,
			http.MethodPost,
			"/api",
			func(c *gin.Context) {
				err := serror.New("test message")
				c.JSON(http.StatusInternalServerError, Response[any]{Message: Message(err.Error())})
			},
			map[string]string{"X-REF-ID": "12345"},
			RefIDMiddleware("X-REF-ID"),
			AutoLoggingMiddleware,
		)

		expect := fmt.Sprintf(`%s=%s`, string(refIDKey), "12345")
		if !bytes.Contains(buf.Bytes(), []byte(expect)) {
			t.Errorf("%q should contain, actual\n%q\n\n", expect, buf.Bytes())
		}
	})
	t.Run("log should contain code when response/code not 0", func(t *testing.T) {
		buf := withTestLogger(t, slog.LevelInfo)
		_, _ = runGinRequest(t,
			http.MethodPost,
			"/api",
			func(c *gin.Context) {
				err := serror.New("test message")
				c.JSON(http.StatusInternalServerError, Response[any]{Code: CodeInternalError, Message: Message(err.Error())})
			},
			map[string]string{"X-REF-ID": "12345"},
			RefIDMiddleware("X-REF-ID"),
			AutoLoggingMiddleware,
		)

		expect := fmt.Sprintf(`code=%s`, string(CodeInternalError))
		if !bytes.Contains(buf.Bytes(), []byte(expect)) {
			t.Errorf("%q should contain, actual\n%q\n\n", expect, buf.Bytes())
		}
	})
	t.Run("log level selected", func(t *testing.T) {
		t.Run("ERROR level for Internal Server Error", func(t *testing.T) {
			buf := withTestLogger(t, slog.LevelInfo)
			_, _ = runGinRequest(t,
				http.MethodPost,
				"/internal",
				func(c *gin.Context) {
					err := serror.New("test message")
					c.JSON(http.StatusInternalServerError, Response[any]{Code: CodeInternalError, Message: Message(err.Error())})
				},
				map[string]string{"X-REF-ID": "12345"},
				RefIDMiddleware("X-REF-ID"),
				AutoLoggingMiddleware,
			)

			if !bytes.Contains(buf.Bytes(), []byte(`level=ERROR`)) {
				t.Errorf(`"level=ERROR" should contain, actual\n%q\n\n`, buf.Bytes())
			}
		})
		t.Run("WARN level for Bad Request", func(t *testing.T) {
			buf := withTestLogger(t, slog.LevelInfo)
			_, _ = runGinRequest(t,
				http.MethodPost,
				"/badrequest",
				func(c *gin.Context) {
					err := serror.New("test message")
					c.JSON(http.StatusBadRequest, Response[any]{Code: CodeBadRequest, Message: Message(err.Error())})
				},
				map[string]string{"X-REF-ID": "12345"},
				RefIDMiddleware("X-REF-ID"),
				AutoLoggingMiddleware,
			)

			if !bytes.Contains(buf.Bytes(), []byte(`level=WARN`)) {
				t.Errorf(`"level=WARN" should contain, actual\n%q\n\n`, buf.Bytes())
			}
		})
	})
	t.Run("response message from serror correct logging", func(t *testing.T) {
		httpw := httptest.NewRecorder()

		ctx, _ := gin.CreateTestContext(httpw)
		w := newWriter(ctx.Writer, map[string]string{})

		defaultLogger := slog.Default()
		defer slog.SetDefault(defaultLogger)

		buf := bytes.NewBuffer([]byte{})

		l := slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{}))
		slog.SetDefault(l)

		err := serror.New("test message")
		w.statusCode = http.StatusInternalServerError
		fmt.Fprintf(w, `{"message": "%s"}`, err)

		if !bytes.Contains(buf.Bytes(), []byte(`msg="test message"`)) {
			t.Errorf("%q should contain, actual\n%q\n\n", `msg="test message"`, buf.Bytes())
		}
		if !bytes.Contains(buf.Bytes(), []byte(`func=app.TestWriter`)) {
			t.Errorf("%q should contain", `func=app.TestWriter`)
		}

		if bytes.Contains(buf.Bytes(), []byte(`((test message+response_writer_middleware_test.go`)) {
			t.Error("this writer does not use serror.DecodeMessage to extract log data")
		}

		if httpw.Body.String() != `{"message": "test message"}` {
			t.Errorf("response json should clean from serror add-ons message:\n%q\n", httpw.Body.String())
		}
	})
	t.Run("response message with escape string", func(t *testing.T) {
		httpw := httptest.NewRecorder()

		ctx, _ := gin.CreateTestContext(httpw)
		w := newWriter(ctx.Writer, map[string]string{})

		defaultLogger := slog.Default()
		defer slog.SetDefault(defaultLogger)

		buf := bytes.NewBuffer([]byte{})

		l := slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{}))
		slog.SetDefault(l)

		err := serror.New("invalid character 'a' looking for beginning of object key string")
		w.statusCode = http.StatusInternalServerError
		fmt.Fprintf(w, `{"message": "%s"}`, err)

		if !bytes.Contains(buf.Bytes(), []byte(`msg="invalid character 'a' looking for beginning of object key string"`)) {
			t.Errorf("%q should contain, actual\n%q\n\n", `msg="test message"`, buf.Bytes())
		}
		if !bytes.Contains(buf.Bytes(), []byte(`func=app.TestWriter`)) {
			t.Errorf("%q should contain", `func=app.TestWriter`)
		}

		if bytes.Contains(buf.Bytes(), []byte(`((invalid character 'a' looking for beginning of object key string+response_writer_middleware_test.go`)) {
			t.Error("this writer does not use serror.DecodeMessage to extract log data")
		}

		if httpw.Body.String() != `{"message": "invalid character 'a' looking for beginning of object key string"}` {
			t.Errorf("response json should clean from serror add-ons message:\n%q\n", httpw.Body.String())
		}
	})
	t.Run("response message with escape string '\u003c' and '\u003e;", func(t *testing.T) {
		httpw := httptest.NewRecorder()

		ctx, _ := gin.CreateTestContext(httpw)
		w := newWriter(ctx.Writer, map[string]string{})

		defaultLogger := slog.Default()
		defer slog.SetDefault(defaultLogger)

		buf := bytes.NewBuffer([]byte{})

		l := slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{}))
		slog.SetDefault(l)

		err := serror.New("invalid character 'a' looking for beginning of object key string")
		w.statusCode = http.StatusInternalServerError
		fmt.Fprintf(w, `{"message": "\u003ctest\u003e%s"}`, err)

		if !bytes.Contains(buf.Bytes(), []byte(`msg="<test>invalid character 'a' looking for beginning of object key string"`)) {
			t.Errorf("%q should contain, actual\n%q\n\n", `msg="test message"`, buf.Bytes())
		}
		if !bytes.Contains(buf.Bytes(), []byte(`func=app.TestWriter`)) {
			t.Errorf("%q should contain", `func=app.TestWriter`)
		}

		if bytes.Contains(buf.Bytes(), []byte(`((\u003ctest\u003einvalid character 'a' looking for beginning of object key string+response_writer_middleware_test.go`)) {
			t.Error("this writer does not use serror.DecodeMessage to extract log data")
		}

		if httpw.Body.String() != `{"message": "<test>invalid character 'a' looking for beginning of object key string"}` {
			t.Errorf("response json should clean from serror add-ons message:\n%q\n", httpw.Body.String())
		}
	})
}

func BenchmarkWriterWriteSerror(b *testing.B) {
	gin.SetMode(gin.ReleaseMode)
	httpw := httptest.NewRecorder()

	ctx, _ := gin.CreateTestContext(httpw)
	ctx.Writer = newWriter(ctx.Writer, map[string]string{})

	defaultLogger := slog.Default()
	defer slog.SetDefault(defaultLogger)

	l := slog.New(slog.NewTextHandler(os.NewFile(0, os.DevNull), &slog.HandlerOptions{}))
	slog.SetDefault(l)

	for range b.N {
		ctx.JSON(500, Response[any]{
			Code:    CodeInternalError,
			Message: Message(serror.New("testing error message").Error()),
		})
	}
}

func BenchmarkWriterWriteSuccess(b *testing.B) {
	gin.SetMode(gin.ReleaseMode)
	httpw := httptest.NewRecorder()

	ctx, _ := gin.CreateTestContext(httpw)
	ctx.Writer = newWriterWithContext(ctx.Writer, context.Background(), map[string]string{})

	defaultLogger := slog.Default()
	defer slog.SetDefault(defaultLogger)
	l := slog.New(slog.NewTextHandler(os.NewFile(0, os.DevNull), &slog.HandlerOptions{}))
	slog.SetDefault(l)

	for range b.N {
		ctx.JSON(200, Response[any]{Code: CodeSuccess})
	}
}
