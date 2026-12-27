package serve

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	otelmetric "go.opentelemetry.io/otel/sdk/metric"
	oteltrace "go.opentelemetry.io/otel/sdk/trace"
	"go.uber.org/fx/fxtest"

	"github.com/thegalactiks/giteway/internal/config"
)

func TestUnknownRoute(t *testing.T) {
	cfg := &config.Config{}
	cfg.ServeConfig.Timeout = 5000
	r := newHTTPServer(fxtest.NewLifecycle(t), oteltrace.NewTracerProvider(), otelmetric.NewMeterProvider(), cfg)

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
	newHTTPServer(lc, oteltrace.NewTracerProvider(), otelmetric.NewMeterProvider(), cfg)

	assert.Error(t, lc.Start(context.Background()))
}
