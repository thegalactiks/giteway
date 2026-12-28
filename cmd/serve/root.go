package serve

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/requestid"
	"github.com/gin-contrib/timeout"
	ginzap "github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	otelmetric "go.opentelemetry.io/otel/sdk/metric"
	oteltrace "go.opentelemetry.io/otel/sdk/trace"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/thegalactiks/giteway/api"
	"github.com/thegalactiks/giteway/github"
	"github.com/thegalactiks/giteway/internal/config"
	"github.com/thegalactiks/giteway/internal/logging"
	"github.com/thegalactiks/giteway/internal/otel"
)

var (
	configFile string
)

func timeoutMiddleware(milliseconds int64) gin.HandlerFunc {
	return timeout.New(
		timeout.WithTimeout(time.Duration(milliseconds)*time.Millisecond),
		timeout.WithResponse(func(ctx *gin.Context) {
			ctx.String(http.StatusRequestTimeout, "timeout")
		}),
	)
}

// recoveryMiddleware logs panics without the request headers, as they can hold tokens.
func recoveryMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(ctx *gin.Context, err any) {
		logger.Error("panic recovered",
			zap.String("method", ctx.Request.Method),
			zap.String("path", ctx.Request.URL.Path),
			zap.Any("error", err),
		)
		_ = ctx.Error(fmt.Errorf("%v", err))
		ctx.AbortWithStatus(http.StatusInternalServerError)
	})
}

func NewServeCmd() (serveCmd *cobra.Command) {
	serveCmd = &cobra.Command{
		Use: "serve",
		Run: func(cmd *cobra.Command, args []string) {
			cfg, err := config.New(configFile)
			if err != nil {
				log.Fatal(err)
			}
			logging.SetConfig(&logging.Config{
				Encoding:    cfg.LoggingConfig.Encoding,
				Level:       zapcore.Level(cfg.LoggingConfig.Level),
				Development: cfg.LoggingConfig.Development,
			})
			// nolint:errcheck
			defer logging.DefaultLogger().Sync()

			tp := otel.InitTracerProvider()
			mp := otel.InitMeterProvider()

			app := fx.New(
				fx.Supply(cfg),
				fx.Supply(logging.DefaultLogger().Desugar()),
				fx.Supply(tp),
				fx.Supply(mp),
				fx.WithLogger(func(log *zap.Logger) fxevent.Logger {
					return &fxevent.ZapLogger{Logger: log.Named("fx")}
				}),
				fx.Invoke(
					printAppInfo,
				),
				fx.Provide(
					github.NewGithubService,
					api.NewHandler,
					newHTTPServer,
				),
				fx.Invoke(
					api.Routes,
					func(r *gin.Engine) {},
				),
			)
			app.Run()
		},
	}

	serveCmd.PersistentFlags().StringVarP(&configFile, "config", "c", "", "config file path")

	return serveCmd
}

func newHTTPServer(lc fx.Lifecycle, tp *oteltrace.TracerProvider, mp *otelmetric.MeterProvider, cfg *config.Config, logger *zap.Logger) *gin.Engine {
	gin.SetMode(gin.DebugMode)
	r := gin.New()

	r.Use(otelgin.Middleware("giteway"))
	r.Use(requestid.New())
	r.Use(ginzap.Ginzap(logger, time.RFC3339, true))
	r.Use(recoveryMiddleware(logger))
	if cfg.ServeConfig.Cors.Enabled {
		r.Use(cors.New(cors.Config{
			AllowOrigins:     cfg.ServeConfig.Cors.AllowOrigins,
			AllowMethods:     cfg.ServeConfig.Cors.AllowedMethods,
			AllowHeaders:     cfg.ServeConfig.Cors.AllowHeaders,
			ExposeHeaders:    cfg.ServeConfig.Cors.ExposeHeaders,
			AllowCredentials: cfg.ServeConfig.Cors.AllowCredentials,
		}))
	}
	r.Use(timeoutMiddleware(cfg.ServeConfig.Timeout))
	// in debug mode, the timeout middleware sends the stack trace of a panic to the client
	r.Use(recoveryMiddleware(logger))
	// without an explicit body, the timeout middleware turns the default 404 into a 200
	r.NoRoute(func(ctx *gin.Context) {
		api.RespondError(ctx, http.StatusNotFound, "route not found")
	})

	srv := &http.Server{
		Addr:        fmt.Sprintf(":%d", cfg.ServeConfig.Port),
		ReadTimeout: 5 * time.Second,
		Handler:     r,
	}
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			logging.FromContext(ctx).Infof("starting server on port:%d", cfg.ServeConfig.Port)
			// listen before returning, so that a busy port fails the start
			listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", srv.Addr)
			if err != nil {
				return err
			}

			go func() {
				if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
					logging.DefaultLogger().Errorw("http server stopped", "err", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logging.FromContext(ctx).Info("server shutdown")

			// stop the server first, so that the last spans and metrics are exported
			err := srv.Shutdown(ctx)
			// export failures, without a collector for instance, do not fail the shutdown
			if otelErr := errors.Join(tp.Shutdown(ctx), mp.Shutdown(ctx)); otelErr != nil {
				logging.FromContext(ctx).Warnw("failed to shutdown OTEL providers", "err", otelErr)
			}

			return err
		},
	})
	return r
}

func printAppInfo(cfg *config.Config) {
	b, _ := json.MarshalIndent(&cfg, "", "  ")
	logging.DefaultLogger().Infof("application information\n%s", string(b))
}
