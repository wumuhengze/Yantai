package log

import (
	"context"
	"fmt"
	"io"
	"os"
	"sync/atomic"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// ---------------------------------------------------------------------------
// Global state
// ---------------------------------------------------------------------------

type loggerBundle struct {
	zap   *zap.Logger
	sugar *zap.SugaredLogger
}

var global atomic.Pointer[loggerBundle]

func init() {
	// No-op logger so calls before Init() are silently discarded rather than panicking.
	noop := zap.NewNop()
	global.Store(&loggerBundle{zap: noop, sugar: noop.Sugar()})
}

// ---------------------------------------------------------------------------
// Initialization
// ---------------------------------------------------------------------------

// Init builds the global logger from cfg and replaces any previously
// configured logger. Pass nil to use DefaultConfig() for zero-config startup.
//
// Typical usage with viper:
//
//	cfg := log.DefaultConfig()
//	_ = v.UnmarshalKey("log", &cfg)   // v is a *viper.Viper
//	log.Init(cfg)
//
// Returns an error only when Level or Format is invalid.
func Init(cfg *Config) error {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	level, err := zapcore.ParseLevel(cfg.Level)
	if err != nil {
		return fmt.Errorf("log.Init: invalid level %q: %w", cfg.Level, err)
	}

	encoder, err := newEncoder(cfg.Format)
	if err != nil {
		return fmt.Errorf("log.Init: %w", err)
	}

	cores := buildCores(cfg, encoder, level)
	if len(cores) == 0 {
		// Fallback: log to stdout when every output is invalid.
		cores = append(cores, zapcore.NewCore(encoder, zapcore.AddSync(os.Stdout), level))
	}

	core := zapcore.NewTee(cores...)

	opts := buildOptions(cfg)

	logger := zap.New(core, opts...)
	global.Store(&loggerBundle{zap: logger, sugar: logger.Sugar()})
	return nil
}

// MustInit is like Init but panics on error. Useful in main() where
// failure to initialize logging is fatal.
func MustInit(cfg *Config) {
	if err := Init(cfg); err != nil {
		panic("log.MustInit: " + err.Error())
	}
}

// Sync flushes any buffered log entries. Call during graceful shutdown
// (typically via defer in main).
func Sync() error {
	return global.Load().zap.Sync()
}

// Reset flushes any buffered entries then replaces the global logger with
// a no-op logger. Useful in tests or when tearing down a logging pipeline.
func Reset() {
	_ = global.Load().zap.Sync()
	noop := zap.NewNop()
	global.Store(&loggerBundle{zap: noop, sugar: noop.Sugar()})
}

// ---------------------------------------------------------------------------
// Accessors
// ---------------------------------------------------------------------------

// L returns the underlying *zap.Logger for advanced use cases
// (custom configuration, third-party integrations, etc.).
// It never returns nil.
func L() *zap.Logger { return global.Load().zap }

// S returns the underlying *zap.SugaredLogger for printf-style logging.
func S() *zap.SugaredLogger { return global.Load().sugar }

// ---------------------------------------------------------------------------
// Convenience methods — structured (zap.Field)
// ---------------------------------------------------------------------------

// Debug logs a message at DebugLevel with optional structured fields.
func Debug(msg string, fields ...zap.Field) { L().Debug(msg, fields...) }

// Info logs a message at InfoLevel with optional structured fields.
func Info(msg string, fields ...zap.Field) { L().Info(msg, fields...) }

// Warn logs a message at WarnLevel with optional structured fields.
func Warn(msg string, fields ...zap.Field) { L().Warn(msg, fields...) }

// Error logs a message at ErrorLevel with optional structured fields.
func Error(msg string, fields ...zap.Field) { L().Error(msg, fields...) }

// Fatal logs a message at FatalLevel then calls os.Exit(1).
func Fatal(msg string, fields ...zap.Field) { L().Fatal(msg, fields...) }

// ---------------------------------------------------------------------------
// Convenience methods — printf-style (sugared)
// ---------------------------------------------------------------------------

// Debugf formats a message at DebugLevel.
func Debugf(template string, args ...interface{}) { S().Debugf(template, args...) }

// Infof formats a message at InfoLevel.
func Infof(template string, args ...interface{}) { S().Infof(template, args...) }

// Warnf formats a message at WarnLevel.
func Warnf(template string, args ...interface{}) { S().Warnf(template, args...) }

// Errorf formats a message at ErrorLevel.
func Errorf(template string, args ...interface{}) { S().Errorf(template, args...) }

// Fatalf formats a message at FatalLevel then calls os.Exit(1).
func Fatalf(template string, args ...interface{}) { S().Fatalf(template, args...) }

// ---------------------------------------------------------------------------
// Context-aware API
// ---------------------------------------------------------------------------

// Ctx returns a *zap.Logger that automatically carries fields extracted
// from ctx (trace_id, user_id, span_id, request_id). Use when chaining
// multiple calls against the same context.
//
//	log.Ctx(ctx).Info("request processed", zap.String("method", r.Method))
//	log.Ctx(ctx).Error("db failure", zap.Error(err))
//
// If ctx carries no known fields an unwrapped *zap.Logger is returned.
func Ctx(ctx context.Context) *zap.Logger {
	fields := extractContextFields(ctx)
	if len(fields) == 0 {
		return L()
	}
	return L().With(fields...)
}

// DebugContext logs a message at DebugLevel, extracting common fields from ctx.
func DebugContext(ctx context.Context, msg string, fields ...zap.Field) {
	Ctx(ctx).Debug(msg, fields...)
}

// InfoContext logs a message at InfoLevel, extracting common fields from ctx.
func InfoContext(ctx context.Context, msg string, fields ...zap.Field) {
	Ctx(ctx).Info(msg, fields...)
}

// WarnContext logs a message at WarnLevel, extracting common fields from ctx.
func WarnContext(ctx context.Context, msg string, fields ...zap.Field) {
	Ctx(ctx).Warn(msg, fields...)
}

// ErrorContext logs a message at ErrorLevel, extracting common fields from ctx.
func ErrorContext(ctx context.Context, msg string, fields ...zap.Field) {
	Ctx(ctx).Error(msg, fields...)
}

// FatalContext logs a message at FatalLevel then calls os.Exit(1).
func FatalContext(ctx context.Context, msg string, fields ...zap.Field) {
	Ctx(ctx).Fatal(msg, fields...)
}

// ---------------------------------------------------------------------------
// Internal helpers
// ---------------------------------------------------------------------------

func newEncoder(format string) (zapcore.Encoder, error) {
	ec := zap.NewProductionEncoderConfig()
	ec.TimeKey = "time"
	ec.EncodeTime = zapcore.ISO8601TimeEncoder

	switch format {
	case "json":
		return zapcore.NewJSONEncoder(ec), nil
	case "console":
		return zapcore.NewConsoleEncoder(ec), nil
	default:
		return nil, fmt.Errorf("unknown format %q (want \"json\" or \"console\")", format)
	}
}

func buildCores(cfg *Config, encoder zapcore.Encoder, level zapcore.LevelEnabler) []zapcore.Core {
	var cores []zapcore.Core
	for _, name := range cfg.Outputs {
		w := writerFor(name, cfg.File)
		if w == nil {
			continue
		}
		cores = append(cores, zapcore.NewCore(encoder, zapcore.AddSync(w), level))
	}
	return cores
}

func writerFor(name string, fc FileConfig) io.Writer {
	switch name {
	case "stdout":
		return os.Stdout
	case "stderr":
		return os.Stderr
	case "file":
		return &lumberjack.Logger{
			Filename:   fc.Path,
			MaxSize:    fc.MaxSize,
			MaxBackups: fc.MaxBackups,
			MaxAge:     fc.MaxAge,
			Compress:   fc.Compress,
			LocalTime:  fc.LocalTime,
		}
	}
	return nil
}

func buildOptions(cfg *Config) []zap.Option {
	var opts []zap.Option

	// AddCallerSkip so the reported caller is the user's call site,
	// not a frame inside this log package.
	opts = append(opts, zap.AddCallerSkip(1))

	if cfg.Development {
		opts = append(opts, zap.Development())
	}
	if !cfg.DisableCaller {
		opts = append(opts, zap.AddCaller())
	}
	if !cfg.DisableStacktrace {
		opts = append(opts, zap.AddStacktrace(zapcore.ErrorLevel))
	}
	if len(cfg.InitialFields) > 0 {
		fields := make([]zap.Field, 0, len(cfg.InitialFields))
		for k, v := range cfg.InitialFields {
			fields = append(fields, zap.Any(k, v))
		}
		opts = append(opts, zap.Fields(fields...))
	}

	return opts
}
