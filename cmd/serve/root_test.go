package serve

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	otelmetric "go.opentelemetry.io/otel/sdk/metric"
	oteltrace "go.opentelemetry.io/otel/sdk/trace"
	"go.uber.org/fx/fxtest"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/thegalactiks/giteway/internal/config"
)

func TestUnknownRoute(t *testing.T) {
	cfg := &config.Config{}
	cfg.ServeConfig.Timeout = 5000
	r := newHTTPServer(fxtest.NewLifecycle(t), oteltrace.NewTracerProvider(), otelmetric.NewMeterProvider(), cfg, zap.NewNop())

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/nope/x", nil))

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestPortAlreadyInUse(t *testing.T) {
	listener, err := net.Listen("tcp", ":0")
	require.NoError(t, err)
	defer func() { _ = listener.Close() }()

	cfg := &config.Config{}
	cfg.ServeConfig.Port = listener.Addr().(*net.TCPAddr).Port
	lc := fxtest.NewLifecycle(t)
	newHTTPServer(lc, oteltrace.NewTracerProvider(), otelmetric.NewMeterProvider(), cfg, zap.NewNop())

	assert.Error(t, lc.Start(context.Background()))
}

func TestRequestLogsUseConfiguredLogger(t *testing.T) {
	for name, tc := range map[string]struct {
		level zapcore.Level
		want  int
	}{
		"info":  {level: zapcore.InfoLevel, want: 1},
		"error": {level: zapcore.ErrorLevel, want: 0},
	} {
		t.Run(name, func(t *testing.T) {
			core, logs := observer.New(tc.level)
			cfg := &config.Config{}
			cfg.ServeConfig.Timeout = 5000
			r := newHTTPServer(fxtest.NewLifecycle(t), oteltrace.NewTracerProvider(), otelmetric.NewMeterProvider(), cfg, zap.New(core))

			r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/nope", nil))

			assert.Equal(t, tc.want, logs.FilterMessage("/nope").Len())
		})
	}
}

func TestPanicLogsUseConfiguredLogger(t *testing.T) {
	core, logs := observer.New(zapcore.ErrorLevel)
	cfg := &config.Config{}
	cfg.ServeConfig.Timeout = 5000
	r := newHTTPServer(fxtest.NewLifecycle(t), oteltrace.NewTracerProvider(), otelmetric.NewMeterProvider(), cfg, zap.New(core))
	r.GET("/panic", func(*gin.Context) { panic("boom") })

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	req.Header.Set("Authorization", "Bearer secret-token")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Empty(t, w.Body.String())
	assert.Equal(t, 1, logs.FilterMessage("panic recovered").Len())
	for _, entry := range logs.All() {
		assert.NotContains(t, fmt.Sprint(entry.ContextMap()), "secret-token")
	}
}
