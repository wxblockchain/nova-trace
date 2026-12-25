package ntrace

import (
	"context"
	"testing"

	nlog "github.com/china-wanxiang-blockchain/nova-log/pkg/nlog"
	"github.com/stretchr/testify/assert"
)

// mockLogger 用于测试
type mockLogger struct {
	lastMsg   string
	lastField []nlog.Field
}

func (m *mockLogger) Trace(msg string, fields ...nlog.Field) { m.lastMsg = msg; m.lastField = fields }
func (m *mockLogger) Debug(msg string, fields ...nlog.Field) { m.lastMsg = msg; m.lastField = fields }
func (m *mockLogger) Info(msg string, fields ...nlog.Field)  { m.lastMsg = msg; m.lastField = fields }
func (m *mockLogger) Warn(msg string, fields ...nlog.Field)  { m.lastMsg = msg; m.lastField = fields }
func (m *mockLogger) Error(msg string, fields ...nlog.Field) { m.lastMsg = msg; m.lastField = fields }
func (m *mockLogger) Fatal(msg string, fields ...nlog.Field) { m.lastMsg = msg; m.lastField = fields }
func (m *mockLogger) Panic(msg string, fields ...nlog.Field) { m.lastMsg = msg; m.lastField = fields }
func (m *mockLogger) Tracef(format string, args ...any)      {}
func (m *mockLogger) Debugf(format string, args ...any)      {}
func (m *mockLogger) Infof(format string, args ...any)       {}
func (m *mockLogger) Warnf(format string, args ...any)       {}
func (m *mockLogger) Errorf(format string, args ...any)      {}
func (m *mockLogger) Fatalf(format string, args ...any)      {}
func (m *mockLogger) Panicf(format string, args ...any)      {}
func (m *mockLogger) WithFields(fields ...nlog.Field) nlog.Logger {
	return &mockLogger{lastField: fields}
}
func (m *mockLogger) WithError(err error) nlog.Logger             { return m }
func (m *mockLogger) WithContext(ctx context.Context) nlog.Logger { return m }
func (m *mockLogger) Sync() error                                 { return nil }
func (m *mockLogger) Close() error                                { return nil }

func TestWrapLoggerNoTraceContext(t *testing.T) {
	ml := &mockLogger{}
	logger := WrapLogger(ml, context.Background())
	assert.NotNil(t, logger)
}

func TestWithTrace(t *testing.T) {
	// WithTrace 应该返回 nlog.Logger，不 panic
	logger := WithTrace(context.Background())
	assert.NotNil(t, logger)
}

func TestWrapLoggerReturnsNlogLogger(t *testing.T) {
	ml := &mockLogger{}
	logger := WrapLogger(ml, context.Background())

	// 返回的就是 nlog.Logger 接口，不是自定义 TraceLogger
	var _ nlog.Logger = logger
}
