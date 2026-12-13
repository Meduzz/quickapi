package http

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

type (
	IDExtractor   func(*gin.Context) string
	MapExtractor  func(*gin.Context) map[string]string
	IntExtractor  func(*gin.Context) int
	BodyExtractor func(any, *gin.Context) (any, error)

	Configurer func(*Config)

	Config struct {
		ID      IDExtractor
		Preload MapExtractor
		Sorting MapExtractor
		Where   MapExtractor
		Skip    IntExtractor
		Take    IntExtractor
		Body    BodyExtractor
		Logger  *slog.Logger
	}
)

const (
	ID      = "id"
	PRELOAD = "preload"
	TAKE    = "take"
	SKIP    = "skip"
	WHERE   = "where"
	SORT    = "sort"
)

func DefaultConfig() *Config {
	cfg := &Config{}

	WithLogger(slog.Default())(cfg)
	WithPathParamIdStrategy(ID)(cfg)
	WithPreloadQueryMapStrategy(PRELOAD)(cfg)
	WithSortingQueryMapStrategy(SORT)(cfg)
	WithWhereQueryMapStrategy(WHERE)(cfg)
	WithSkipQueryIntStrategy(SKIP, 0)(cfg)
	WithTakeQueryIntStrategy(TAKE, 25)(cfg)
	WithJsonBodyExtractor()(cfg)

	return cfg
}

func WithPathParamIdStrategy(param string) Configurer {
	return func(c *Config) {
		c.ID = ExtractPathParam(param)
	}
}

func WithQueryParamIdStrategy(param string) Configurer {
	return func(c *Config) {
		c.ID = func(ctx *gin.Context) string {
			return ctx.Query(param)
		}
	}
}

func WithPreloadQueryMapStrategy(param string) Configurer {
	return func(c *Config) {
		c.Preload = ExtractQueryMap(param)
	}
}

func WithSortingQueryMapStrategy(param string) Configurer {
	return func(c *Config) {
		c.Sorting = ExtractQueryMap(param)
	}
}

func WithWhereQueryMapStrategy(param string) Configurer {
	return func(c *Config) {
		c.Where = ExtractQueryMap(param)
	}
}

func WithSkipQueryIntStrategy(param string, defaultValue int) Configurer {
	return func(c *Config) {
		c.Skip = ExtractQueryInt(param, defaultValue)
	}
}

func WithTakeQueryIntStrategy(param string, defaultValue int) Configurer {
	return func(c *Config) {
		c.Take = ExtractQueryInt(param, defaultValue)
	}
}

func WithJsonBodyExtractor() Configurer {
	return func(c *Config) {
		c.Body = ExtractBody
	}
}

func WithLogger(logger *slog.Logger) Configurer {
	return func(c *Config) {
		if logger == nil {
			logger = slog.Default()
		}
		c.Logger = logger
	}
}

// RequestLogger returns gin middleware which logs every request as a
// structured entry through the configured logger.
func (c *Config) RequestLogger() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		start := time.Now()

		ctx.Next()

		c.Logger.Info("request",
			"method", ctx.Request.Method,
			"path", ctx.Request.URL.Path,
			"status", ctx.Writer.Status(),
			"latency", time.Since(start),
			"ip", ctx.ClientIP(),
		)
	}
}
