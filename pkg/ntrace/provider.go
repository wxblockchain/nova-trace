package ntrace

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	sdkresource "go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"
)

// Protocol 导出协议类型
type Protocol string

const (
	ProtocolGRPC Protocol = "grpc"
	ProtocolHTTP Protocol = "http"
)

// Sampler 采样器类型
type Sampler string

const (
	SamplerAlways      Sampler = "always"
	SamplerNever       Sampler = "never"
	SamplerRatio       Sampler = "ratio"
	SamplerParentBased Sampler = "parent-based"
)

// Config 链路追踪配置
type Config struct {
	// ServiceName 服务名称，必填
	ServiceName string `mapstructure:"service_name"`
	// Env 运行环境
	Env string `mapstructure:"env"`
	// Endpoint OTLP 接收端地址
	Endpoint string `mapstructure:"endpoint"`
	// Protocol 导出协议：grpc 或 http
	Protocol Protocol `mapstructure:"protocol"`
	// Insecure 是否使用不安全连接（无 TLS）
	Insecure bool `mapstructure:"insecure"`
	// Headers 附加到导出请求的 HTTP 头
	Headers map[string]string `mapstructure:"headers"`
	// Sampler 采样器类型
	Sampler Sampler `mapstructure:"sampler"`
	// SamplingRatio 采样比率，仅在 Sampler 为 ratio 时有效，取值 [0, 1]
	SamplingRatio float64 `mapstructure:"sampling_ratio"`
	// Enabled 是否启用追踪
	Enabled bool `mapstructure:"enabled"`
}

// Validate 校验配置
func (c *Config) Validate() error {
	if c.ServiceName == "" {
		return fmt.Errorf("service_name is required")
	}
	switch c.Protocol {
	case ProtocolGRPC, ProtocolHTTP:
	default:
		return fmt.Errorf("invalid protocol: %s (must be 'grpc' or 'http')", c.Protocol)
	}
	switch c.Sampler {
	case SamplerAlways, SamplerNever, SamplerRatio, SamplerParentBased, "":
	default:
		return fmt.Errorf("invalid sampler: %s", c.Sampler)
	}
	if c.Sampler == SamplerRatio && (c.SamplingRatio < 0 || c.SamplingRatio > 1) {
		return fmt.Errorf("sampling_ratio must be between 0 and 1, got %f", c.SamplingRatio)
	}
	return nil
}

// TracerProvider 封装 OpenTelemetry TracerProvider 和相关资源
type TracerProvider struct {
	provider *sdktrace.TracerProvider
	tracer   trace.Tracer
	config   *Config
}

var _tracer trace.Tracer
var _globalProvider *TracerProvider

// Init 创建 TracerProvider
// 在应用执行完成需要执行shutdown
func Init(cfg *Config) (*TracerProvider, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config is nil")
	}

	// 创建采样器
	sampler := createSampler(cfg)

	// 未启用或未配置 Endpoint 时，创建不导出的 TracerProvider
	if !cfg.Enabled || cfg.Endpoint == "" {
		provider := sdktrace.NewTracerProvider(
			sdktrace.WithSampler(sampler),
		)

		otel.SetTracerProvider(provider)
		otel.SetTextMapPropagator(
			propagation.NewCompositeTextMapPropagator(
				propagation.TraceContext{}, // 传递 TraceID，串联链路（必须）
				propagation.Baggage{},      // 传递自定义数据（可选）
			),
		)
		tracer := provider.Tracer(
			cfg.ServiceName,
			trace.WithInstrumentationVersion("0.1.0"),
		)
		_tracer = tracer
		tp := &TracerProvider{
			provider: provider,
			tracer:   tracer,
			config:   cfg,
		}
		_globalProvider = tp
		return tp, nil
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	// 创建导出器
	exp, err := createExporter(cfg)
	if err != nil {
		return nil, fmt.Errorf("create exporter: %w", err)
	}

	// 创建资源
	res, err := sdkresource.New(
		context.Background(),
		sdkresource.WithAttributes(
			semconv.ServiceNameKey.String(cfg.ServiceName),
			semconv.DeploymentEnvironmentKey.String(cfg.Env),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("create resource: %w", err)
	}

	// 创建 TracerProvider
	opts := []sdktrace.TracerProviderOption{
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sampler),
	}
	provider := sdktrace.NewTracerProvider(opts...)

	// 设置全局 TracerProvider 和 TextMapPropagator
	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(
		propagation.NewCompositeTextMapPropagator(
			propagation.TraceContext{}, // 传递 TraceID，串联链路（必须）
			propagation.Baggage{},      // 传递自定义数据（可选）
		),
	)
	tracer := provider.Tracer(
		cfg.ServiceName,
		trace.WithInstrumentationVersion("0.1.0"),
	)
	_tracer = tracer
	tp := &TracerProvider{
		provider: provider,
		tracer:   tracer,
		config:   cfg,
	}
	_globalProvider = tp
	return tp, nil
}

// Tracer 返回全局 Tracer
func (tp *TracerProvider) Tracer() trace.Tracer {
	return tp.tracer
}

// Shutdown 优雅关闭 TracerProvider
func (tp *TracerProvider) Shutdown(ctx context.Context) error {
	if tp.provider != nil {
		return tp.provider.Shutdown(ctx)
	}
	return nil
}

// ForceFlush 强制刷新待导出的 Span
func (tp *TracerProvider) ForceFlush(ctx context.Context) error {
	if tp.provider != nil {
		return tp.provider.ForceFlush(ctx)
	}
	return nil
}

// Config 返回配置
func (tp *TracerProvider) Config() *Config {
	return tp.config
}

// GetTracer 返回全局 Tracer
func GetTracer() trace.Tracer {
	return _tracer
}

// Shutdown 关闭全局 TracerProvider
func Shutdown(ctx context.Context) error {
	if _globalProvider != nil {
		return _globalProvider.Shutdown(ctx)
	}
	return nil
}

// ---- 内部辅助函数 ----

func createExporter(cfg *Config) (sdktrace.SpanExporter, error) {
	client := createClient(cfg)
	return otlptrace.New(context.Background(), client)
}

func createClient(cfg *Config) otlptrace.Client {
	switch cfg.Protocol {
	case ProtocolHTTP:
		opts := []otlptracehttp.Option{
			otlptracehttp.WithEndpoint(cfg.Endpoint),
		}
		if cfg.Insecure {
			opts = append(opts, otlptracehttp.WithInsecure())
		}
		if len(cfg.Headers) > 0 {
			opts = append(opts, otlptracehttp.WithHeaders(cfg.Headers))
		}
		return otlptracehttp.NewClient(opts...)
	default: // grpc
		//opts := []otlptracegrpc.Option{
		//	otlptracegrpc.WithEndpoint(cfg.Endpoint),
		//}
		//if cfg.Insecure {
		//	opts = append(opts, otlptracegrpc.WithInsecure())
		//}
		//if len(cfg.Headers) > 0 {
		//	opts = append(opts, otlptracegrpc.WithHeaders(cfg.Headers))
		//}
		//return otlptracegrpc.NewClient(opts...)
		return nil
	}
}

func createSampler(cfg *Config) sdktrace.Sampler {
	switch cfg.Sampler {
	case SamplerAlways:
		return sdktrace.AlwaysSample()
	case SamplerNever:
		return sdktrace.NeverSample()
	case SamplerRatio:
		return sdktrace.TraceIDRatioBased(cfg.SamplingRatio)
	case SamplerParentBased, "":
		fallthrough
	default:
		return sdktrace.ParentBased(
			sdktrace.TraceIDRatioBased(1.0),
		)
	}
}
