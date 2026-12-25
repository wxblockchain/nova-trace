package ntrace

import (
	"context"

	"github.com/china-wanxiang-blockchain/nova-log/pkg/nlog"

	"go.opentelemetry.io/otel/trace"
)

const (
	// TraceIDKey 日志中 trace_id 的 key
	TraceIDKey = "trace_id"
	// SpanIDKey 日志中 span_id 的 key
	SpanIDKey = "span_id"
)

// WithTrace 返回带 trace context 的 Logger，自动从 ctx 提取 trace_id/span_id 注入日志字段。
// 快捷方式，基于 nlog 全局 Logger。
func WithTrace(ctx context.Context) nlog.Logger {
	return wrapLogger(nlog.GetLogger(), ctx)
}

// WrapLogger 用 trace context 包装 Logger，自动从 ctx 提取 trace_id/span_id 注入日志字段。
// 适用于自定义 Logger 实例的场景。
func WrapLogger(logger nlog.Logger, ctx context.Context) nlog.Logger {
	return wrapLogger(logger, ctx)
}

func wrapLogger(logger nlog.Logger, ctx context.Context) nlog.Logger {
	fields := traceFields(ctx)
	if len(fields) == 0 {
		return logger.WithContext(ctx)
	}
	return logger.WithContext(ctx).WithFields(fields...)
}

// traceFields 从 context 提取 trace 字段
func traceFields(ctx context.Context) []nlog.Field {
	if ctx == nil {
		return nil
	}
	spanCtx := trace.SpanContextFromContext(ctx)
	if !spanCtx.IsValid() {
		return nil
	}
	return []nlog.Field{
		nlog.String(TraceIDKey, spanCtx.TraceID().String()),
		nlog.String(SpanIDKey, spanCtx.SpanID().String()),
	}
}
