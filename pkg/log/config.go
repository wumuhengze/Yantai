// Package log provides a structured, leveled logger built on zap and lumberjack.
// It supports zero-config startup, viper-backed configuration, multi-output
// (stdout/stderr/file with rotation), and automatic extraction of trace/user
// fields from context.
package log

// Config holds the logging configuration.
// It carries mapstructure tags for direct viper unmarshaling.
type Config struct {
	// Level sets the minimum log level for all outputs.
	// Valid values: debug, info, warn, error, fatal.
	// Default: "info"
	Level string `yaml:"level" json:"level" mapstructure:"level"`

	// Format controls the log output format.
	// "json" outputs newline-delimited JSON. "console" outputs human-readable text.
	// Default: "json"
	Format string `yaml:"format" json:"format" mapstructure:"format"`

	// Outputs specifies the output targets. Order is preserved.
	// Supported values: "stdout", "stderr", "file".
	// Default: ["stdout"]
	Outputs []string `yaml:"outputs" json:"outputs" mapstructure:"outputs"`

	// File configures file-based output. Only used when "file" is in Outputs.
	File FileConfig `yaml:"file" json:"file" mapstructure:"file"`

	// Development enables development mode (DPanic panics, more verbose stack traces).
	// Default: false
	Development bool `yaml:"development" json:"development" mapstructure:"development"`

	// DisableCaller suppresses automatic caller file/line annotation.
	// Default: false
	DisableCaller bool `yaml:"disable_caller" json:"disable_caller" mapstructure:"disable_caller"`

	// DisableStacktrace suppresses automatic stack trace capture at Error and above.
	// Default: false
	DisableStacktrace bool `yaml:"disable_stacktrace" json:"disable_stacktrace" mapstructure:"disable_stacktrace"`

	// InitialFields are key-value pairs automatically added to every log entry.
	// Useful for service name, environment, version, etc.
	//
	// Example:
	//   InitialFields: map[string]interface{}{"service": "order-api", "env": "prod"}
	InitialFields map[string]interface{} `yaml:"initial_fields" json:"initial_fields" mapstructure:"initial_fields"`
}

// FileConfig configures file-based log output using lumberjack for rotation.
type FileConfig struct {
	// Path is the log file path. Required when "file" is in Outputs.
	// Default: "logs/app.log"
	Path string `yaml:"path" json:"path" mapstructure:"path"`

	// MaxSize is the maximum size in megabytes before the log file is rotated.
	// Default: 100
	MaxSize int `yaml:"max_size" json:"max_size" mapstructure:"max_size"`

	// MaxBackups is the maximum number of old log files to retain.
	// Default: 30
	MaxBackups int `yaml:"max_backups" json:"max_backups" mapstructure:"max_backups"`

	// MaxAge is the maximum number of days to retain old log files.
	// 0 means never delete based on age.
	// Default: 30
	MaxAge int `yaml:"max_age" json:"max_age" mapstructure:"max_age"`

	// Compress determines whether rotated log files are gzip-compressed.
	// Default: true
	Compress bool `yaml:"compress" json:"compress" mapstructure:"compress"`

	// LocalTime determines whether the backup filename timestamp uses the
	// server's local time. Default is UTC.
	// Default: false
	LocalTime bool `yaml:"local_time" json:"local_time" mapstructure:"local_time"`
}

// DefaultConfig returns a Config populated with sensible defaults.
// Use as a starting point and override specific fields, or pass to Init()
// directly for zero-config startup.
func DefaultConfig() *Config {
	return &Config{
		Level:              "info",
		Format:             "json",
		Outputs:            []string{"stdout"},
		Development:        false,
		DisableCaller:      false,
		DisableStacktrace:  false,
		File: FileConfig{
			Path:       "logs/app.log",
			MaxSize:    100, // MB
			MaxBackups: 30,
			MaxAge:     30, // days
			Compress:   true,
			LocalTime:  false,
		},
	}
}
