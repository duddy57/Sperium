package logs

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	logger := New("test-service")
	assert.NotNil(t, logger)
}

func TestNewWithWriter(t *testing.T) {
	tests := []struct {
		name     string
		logLevel string
		logFunc  func(l *slog.Logger)
		contains string
	}{
		{
			name:     "default log level info logs info",
			logLevel: "",
			logFunc: func(l *slog.Logger) {
				l.Info("hello info")
			},
			contains: `"msg":"hello info"`,
		},
		{
			name:     "debug log level",
			logLevel: "debug",
			logFunc: func(l *slog.Logger) {
				l.Debug("hello debug")
			},
			contains: `"msg":"hello debug"`,
		},
		{
			name:     "warn log level",
			logLevel: "warn",
			logFunc: func(l *slog.Logger) {
				l.Warn("hello warn")
			},
			contains: `"msg":"hello warn"`,
		},
		{
			name:     "error log level",
			logLevel: "error",
			logFunc: func(l *slog.Logger) {
				l.Error("hello error")
			},
			contains: `"msg":"hello error"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.logLevel != "" {
				t.Setenv("LOG_LEVEL", tt.logLevel)
			}
			var buf bytes.Buffer
			logger := NewWithWriter("test-service", &buf)
			assert.NotNil(t, logger)

			tt.logFunc(logger)
			assert.Contains(t, buf.String(), tt.contains)
			assert.Contains(t, buf.String(), `"service":"test-service"`)
		})
	}
}
