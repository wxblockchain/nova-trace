package ntrace

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// defaultConfig 返回默认配置
func defaultConfig() *Config {
	return &Config{
		ServiceName:   "unknown-service",
		Env:           "prod",
		Endpoint:      "localhost:4317",
		Protocol:      ProtocolGRPC,
		Insecure:      true,
		Sampler:       SamplerParentBased,
		SamplingRatio: 1.0,
		Enabled:       true,
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := defaultConfig()
	assert.Equal(t, "unknown-service", cfg.ServiceName)
	assert.Equal(t, "prod", cfg.Env)
	assert.Equal(t, "localhost:4317", cfg.Endpoint)
	assert.Equal(t, ProtocolGRPC, cfg.Protocol)
	assert.Equal(t, true, cfg.Insecure)
	assert.Equal(t, SamplerParentBased, cfg.Sampler)
	assert.Equal(t, 1.0, cfg.SamplingRatio)
	assert.Equal(t, true, cfg.Enabled)
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name:    "valid default config",
			config:  defaultConfig(),
			wantErr: false,
		},
		{
			name: "empty service name",
			config: &Config{
				ServiceName: "",
				Protocol:    ProtocolGRPC,
				Sampler:     SamplerAlways,
			},
			wantErr: true,
		},
		{
			name: "invalid protocol",
			config: &Config{
				ServiceName: "test",
				Protocol:    "invalid",
				Sampler:     SamplerAlways,
			},
			wantErr: true,
		},
		{
			name: "invalid sampler",
			config: &Config{
				ServiceName: "test",
				Protocol:    ProtocolGRPC,
				Sampler:     "invalid",
			},
			wantErr: true,
		},
		{
			name: "ratio sampler out of range",
			config: &Config{
				ServiceName:   "test",
				Protocol:      ProtocolGRPC,
				Sampler:       SamplerRatio,
				SamplingRatio: 1.5,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestConfigDirectAssignment(t *testing.T) {
	cfg := defaultConfig()
	cfg.ServiceName = "my-service"
	cfg.Env = "dev"
	cfg.Endpoint = "collector:4318"
	cfg.Protocol = ProtocolHTTP
	cfg.Insecure = false
	cfg.Sampler = SamplerAlways
	cfg.SamplingRatio = 0.5
	cfg.Enabled = false

	assert.Equal(t, "my-service", cfg.ServiceName)
	assert.Equal(t, "dev", cfg.Env)
	assert.Equal(t, "collector:4318", cfg.Endpoint)
	assert.Equal(t, ProtocolHTTP, cfg.Protocol)
	assert.False(t, cfg.Insecure)
	assert.Equal(t, SamplerAlways, cfg.Sampler)
	assert.Equal(t, 0.5, cfg.SamplingRatio)
	assert.False(t, cfg.Enabled)
}

func TestInitDisabled(t *testing.T) {
	cfg := defaultConfig()
	cfg.Enabled = false
	_, err := Init(cfg)
	require.NoError(t, err)

	// 禁用模式下 Tracer 应该是 NoopTracer
	tracer := GetTracer()
	assert.NotNil(t, tracer)

	// 清理
	_ = Shutdown(context.Background())
}

func TestTraceIDAndSpanID(t *testing.T) {
	// 在没有有效 span 时返回空字符串
	ctx := context.Background()
	assert.Equal(t, "", TraceID(ctx))
	assert.Equal(t, "", SpanID(ctx))
	assert.False(t, HasSpan(ctx))
}

func TestAttributeHelpers(t *testing.T) {
	assert.Equal(t, attribute.String("k", "v"), StringAttr("k", "v"))
	assert.Equal(t, attribute.Int("k", 1), IntAttr("k", 1))
	assert.Equal(t, attribute.Int64("k", 1), Int64Attr("k", 1))
	assert.Equal(t, attribute.Float64("k", 1.0), Float64Attr("k", 1.0))
	assert.Equal(t, attribute.Bool("k", true), BoolAttr("k", true))
}

func TestSpanHelpers(t *testing.T) {
	cfg := defaultConfig()
	cfg.Enabled = false
	_, err := Init(cfg)
	require.NoError(t, err)
	defer Shutdown(context.Background())

	ctx := context.Background()
	ctx, span := StartSpan(ctx, "test-operation")
	defer EndSpan(span)

	assert.NotNil(t, span)
	// NoopTracer 产生的 span 不会创建有效的 SpanContext
	// HasSpan 仅在有效 SpanContext 时返回 true

	// Noop span 的 trace id 为空
	spanCtx := trace.SpanContextFromContext(ctx)
	if spanCtx.IsValid() {
		assert.NotEmpty(t, TraceID(ctx))
		assert.NotEmpty(t, SpanID(ctx))
	}

	// 测试 SetSpanAttributes
	SetSpanAttributes(span, StringAttr("key", "value"))

	// 测试 SetSpanStatus
	SetSpanStatus(span, codes.Ok, "")

	// 测试 AddSpanEvent
	AddSpanEvent(span, "test-event", StringAttr("event.key", "event.value"))

	// 测试 RecordError
	RecordError(span, assert.AnError)
}

func TestDo(t *testing.T) {
	cfg := defaultConfig()
	cfg.Enabled = false
	_, err := Init(cfg)
	require.NoError(t, err)
	defer Shutdown(context.Background())

	// 成功执行
	err = Do(context.Background(), "test-do", func(ctx context.Context) error {
		return nil
	})
	assert.NoError(t, err)

	// 执行出错
	err = Do(context.Background(), "test-do-error", func(ctx context.Context) error {
		return assert.AnError
	})
	assert.Error(t, err)
}
