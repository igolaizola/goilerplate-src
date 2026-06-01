package logger

import (
	"log/slog"
	"os"
	"strings"

	"github.com/getsentry/sentry-go"
	"github.com/lmittmann/tint"
	"github.com/mattn/go-isatty"
	slogmulti "github.com/samber/slog-multi"
	slogsentry "github.com/samber/slog-sentry/v2"
)

// Log is the global logger instance.
var Log *slog.Logger

// Options configures the global logger from .env (LOG_LEVEL / LOG_FORMAT /
// SENTRY_DSN), so logging is tunable without code changes.
type Options struct {
	// Level: "debug", "info", "warn" or "error". Empty = debug in dev, info in prod.
	Level string
	// Format: "pretty" (colored, for humans) or "json" (for log tools). Default pretty.
	Format string
	// IsDev toggles the default level when Level is empty.
	IsDev bool
	// SentryDSN, when set, ships errors to Sentry via a separate handler.
	SentryDSN string
}

// Init builds the logger from opts and installs it as the slog default. The
// console handler is pretty or json; if SentryDSN is set, a Sentry handler
// (errors only) runs alongside it, independent of the console format.
func Init(opts Options) {
	level := parseLevel(opts.Level, opts.IsDev)

	var console slog.Handler
	if strings.ToLower(opts.Format) == "json" {
		console = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})
	} else {
		console = tint.NewHandler(os.Stdout, &tint.Options{
			Level:      level,
			TimeFormat: "15:04:05.000 MST",
			// Drop color when stdout is not a terminal (file, journald, shipper).
			NoColor: !isatty.IsTerminal(os.Stdout.Fd()),
		})
	}

	handlers := []slog.Handler{console}
	if opts.SentryDSN != "" {
		if err := sentry.Init(sentry.ClientOptions{
			Dsn:              opts.SentryDSN,
			TracesSampleRate: 1.0,
		}); err == nil {
			handlers = append(handlers, slogsentry.Option{Level: slog.LevelError}.NewSentryHandler())
			sentry.CaptureMessage("Sentry initialized successfully")
		}
	}

	var handler slog.Handler
	if len(handlers) > 1 {
		handler = slogmulti.Fanout(handlers...)
	} else {
		handler = handlers[0]
	}

	Log = slog.New(handler)
	slog.SetDefault(Log)
}

// parseLevel maps a level string to slog.Level. Empty = debug in dev, info in prod.
func parseLevel(s string, isDev bool) slog.Level {
	switch strings.ToLower(s) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	case "":
		// fall through to env default
	default:
		slog.Warn("unknown LOG_LEVEL, using default", "value", s)
	}
	if isDev {
		return slog.LevelDebug
	}
	return slog.LevelInfo
}
