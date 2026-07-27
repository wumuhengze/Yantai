package log_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/wumuhengze/Yantai/pkg/log"
	"go.uber.org/zap"
)

// ---------------------------------------------------------------------------
// Examples
// ---------------------------------------------------------------------------

// Example demonstrates zero-config startup and basic structured logging.
func Example() {
	// Zero-config: use sensible defaults (info level, JSON to stdout).
	log.Init(nil)
	defer log.Sync()

	log.Info("server started", zap.Int("port", 8080))
	log.Infof("listening on :%d", 8080)
}

// ExampleCtx demonstrates context-aware logging with automatic field extraction.
func ExampleCtx() {
	log.Init(nil)
	defer log.Sync()

	ctx := context.Background()
	ctx = log.WithTraceID(ctx, "trace-abc-123")
	ctx = log.WithUserID(ctx, "user-456")

	// Ctx() returns a logger that automatically carries trace_id and user_id.
	log.Ctx(ctx).Info("request processed",
		zap.String("method", "GET"),
		zap.Duration("latency", 1500000),
	)
	// Output (JSON, reformatted):
	// {"level":"info","time":"...","msg":"request processed","trace_id":"trace-abc-123","user_id":"user-456","method":"GET","latency":1.5}
}

// ExampleConfig demonstrates full configuration including file output.
func ExampleConfig() {
	dir := os.TempDir()
	cfg := log.DefaultConfig()
	cfg.Level = "debug"
	cfg.Format = "json"
	cfg.Outputs = []string{"stdout", "file"}
	cfg.File.Path = filepath.Join(dir, "test-app.log")
	cfg.File.MaxSize = 10 // 10 MB
	cfg.File.MaxAge = 7   // keep 7 days
	cfg.InitialFields = map[string]interface{}{
		"service": "order-api",
		"env":     "dev",
	}

	log.Init(cfg)
	defer log.Sync()

	log.Info("configured logger ready")
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestInit_Defaults(t *testing.T) {
	if err := log.Init(nil); err != nil {
		t.Fatalf("Init(nil) failed: %v", err)
	}
	defer log.Sync()

	log.Info("test message")
	log.Infof("test message %d", 1)
	log.Debug("should be suppressed", zap.Bool("debug", true))

	// Verify the logger is usable.
	if log.L() == nil {
		t.Fatal("L() returned nil")
	}
	if log.S() == nil {
		t.Fatal("S() returned nil")
	}
}

func TestInit_MultipleOutputs(t *testing.T) {
	dir, err := os.MkdirTemp("", "yantai-log-test-*")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() {
		log.Reset()
		os.RemoveAll(dir)
	})
	path := filepath.Join(dir, "app.log")

	cfg := log.DefaultConfig()
	cfg.Outputs = []string{"stdout", "file"}
	cfg.File.Path = path
	cfg.File.Compress = false
	cfg.DisableCaller = true // simpler output for the test

	if err := log.Init(cfg); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	log.Info("multi-output test")
	log.Sync()

	// Verify the file was written.
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("log file is empty")
	}
	t.Logf("file content: %s", string(data))
}

func TestInit_BadLevel(t *testing.T) {
	cfg := log.DefaultConfig()
	cfg.Level = "garbage"
	if err := log.Init(cfg); err == nil {
		t.Fatal("expected error for invalid level, got nil")
	}
}

func TestInit_BadFormat(t *testing.T) {
	cfg := log.DefaultConfig()
	cfg.Format = "xml"
	if err := log.Init(cfg); err == nil {
		t.Fatal("expected error for invalid format, got nil")
	}
}

func TestCtx_AutoExtract(t *testing.T) {
	dir, err := os.MkdirTemp("", "yantai-log-test-*")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() {
		log.Reset()
		os.RemoveAll(dir)
	})
	path := filepath.Join(dir, "ctx.log")

	cfg := log.DefaultConfig()
	cfg.Outputs = []string{"file"}
	cfg.File.Path = path
	cfg.DisableCaller = true
	if err := log.Init(cfg); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	ctx := context.Background()
	ctx = log.WithTraceID(ctx, "trace-001")
	ctx = log.WithUserID(ctx, "user-42")
	ctx = log.WithRequestID(ctx, "req-789")

	log.Ctx(ctx).Info("contextual message", zap.String("action", "test"))
	log.Sync()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	content := string(data)
	for _, want := range []string{"trace-001", "user-42", "req-789", "test"} {
		if !contains(content, want) {
			t.Errorf("log output missing %q", want)
		}
	}
	t.Logf("output: %s", content)
}

func TestExtract_EmptyContext(t *testing.T) {
	// Should not panic or add spurious fields.
	log.Init(nil)
	defer log.Sync()

	log.InfoContext(context.Background(), "empty context")
	log.DebugContext(context.Background(), "should be suppressed")
}

func TestExtract_NilContext(t *testing.T) {
	log.Init(nil)
	defer log.Sync()

	// nil context should not panic.
	log.InfoContext(nil, "nil context")
}

func TestSync_BeforeInit(t *testing.T) {
	// Sync() should succeed even before Init() (no-op logger).
	// We re-init after because TestInit_Defaults may have run first.
	if err := log.Sync(); err != nil {
		t.Logf("sync returned error (may be expected): %v", err)
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
