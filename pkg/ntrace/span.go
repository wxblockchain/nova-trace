package ntrace

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// StartSpan 创建并启动一个新的 Span，返回附带 Span 的新 context 和 Span 本身
func StartSpan(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	if _tracer == nil {
		return ctx, trace.SpanFromContext(ctx)
	}
	return _tracer.Start(ctx, name, opts...)
}

// EndSpan 结束 Span
func EndSpan(span trace.Span) {
	if span != nil {
		span.End()
	}
}

// SpanFromContext 从 context 获取当前 Span
func SpanFromContext(ctx context.Context) trace.Span {
	return trace.SpanFromContext(ctx)
}

// SpanContextFromContext 从 context 获取 SpanContext
func SpanContextFromContext(ctx context.Context) trace.SpanContext {
	return trace.SpanContextFromContext(ctx)
}

// SetSpanAttributes 设置 Span 属性
func SetSpanAttributes(span trace.Span, attrs ...attribute.KeyValue) {
	if span != nil {
		span.SetAttributes(attrs...)
	}
}

// SetSpanStatus 设置 Span 状态
func SetSpanStatus(span trace.Span, code codes.Code, description string) {
	if span != nil {
		span.SetStatus(code, description)
	}
}

// RecordError 记录错误到 Span
func RecordError(span trace.Span, err error, opts ...trace.EventOption) {
	if span != nil && err != nil {
		span.RecordError(err, opts...)
	}
}

// AddSpanEvent 添加 Span 事件
func AddSpanEvent(span trace.Span, name string, attrs ...attribute.KeyValue) {
	if span != nil {
		span.AddEvent(name, trace.WithAttributes(attrs...))
	}
}

// IsSampled 判断当前 context 中的 Span 是否被采样
func IsSampled(ctx context.Context) bool {
	spanCtx := trace.SpanContextFromContext(ctx)
	return spanCtx.IsSampled()
}

// HasSpan 判断 context 中是否存在有效的 Span
func HasSpan(ctx context.Context) bool {
	spanCtx := trace.SpanContextFromContext(ctx)
	return spanCtx.IsValid()
}

// ---- TraceID / SpanID 提取 ----

// TraceID 从 context 获取 TraceID 字符串
func TraceID(ctx context.Context) string {
	spanCtx := trace.SpanContextFromContext(ctx)
	if spanCtx.IsValid() {
		return spanCtx.TraceID().String()
	}
	return ""
}

// SpanID 从 context 获取 SpanID 字符串
func SpanID(ctx context.Context) string {
	spanCtx := trace.SpanContextFromContext(ctx)
	if spanCtx.IsValid() {
		return spanCtx.SpanID().String()
	}
	return ""
}

// ---- 便捷属性构造函数 ----

// StringAttr 创建字符串类型属性
func StringAttr(key, value string) attribute.KeyValue {
	return attribute.String(key, value)
}

// IntAttr 创建整数类型属性
func IntAttr(key string, value int) attribute.KeyValue {
	return attribute.Int(key, value)
}

// Int64Attr 创建 int64 类型属性
func Int64Attr(key string, value int64) attribute.KeyValue {
	return attribute.Int64(key, value)
}

// Float64Attr 创建 float64 类型属性
func Float64Attr(key string, value float64) attribute.KeyValue {
	return attribute.Float64(key, value)
}

// BoolAttr 创建布尔类型属性
func BoolAttr(key string, value bool) attribute.KeyValue {
	return attribute.Bool(key, value)
}

// ---- Span 便捷执行模式 ----

// Do 在新的 Span 中执行函数，自动结束 Span
func Do(ctx context.Context, name string, fn func(ctx context.Context) error, opts ...trace.SpanStartOption) error {
	ctx, span := StartSpan(ctx, name, opts...)
	defer EndSpan(span)

	if err := fn(ctx); err != nil {
		RecordError(span, err)
		SetSpanStatus(span, codes.Error, err.Error())
		return err
	}

	SetSpanStatus(span, codes.Ok, "")
	return nil
}
