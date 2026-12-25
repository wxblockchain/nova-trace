# nova-trace

基于 [OpenTelemetry](https://opentelemetry.io/) 的分布式链路追踪封装库，提供简洁的 API 用于链路追踪、Span 管理和日志关联。

## 安装

```bash
go get github.com/china-wanxiang-blockchain/nova-trace
```

## 快速开始

### 1. 初始化

```go
import ntrace "github.com/china-wanxiang-blockchain/nova-trace/pkg/ntrace"

func main() {
    cfg := &cfg.Trace //trace配置
    cfg.ServiceName = cfg.App.ServiceName //项目名称配置
    cfg.Env = string(cfg.Env)

    tp, err := ntrace.Init(cfg)
    if err != nil {
        log.Fatal(err)
    }
    defer tp.Shutdown(context.Background())
}
```

### 2. 创建 Span

```go
ctx, span := ntrace.StartSpan(ctx, "operation-name")
defer ntrace.EndSpan(span)

// 设置属性
ntrace.SetSpanAttributes(span,
    ntrace.StringAttr("user.id", "12345"),
    ntrace.IntAttr("retry.count", 3),
)

// 记录错误
ntrace.RecordError(span, err)
ntrace.SetSpanStatus(span, codes.Error, err.Error())
```

### 3. 使用 Do 便捷模式

`Do` 自动创建 Span、结束 Span，并根据返回值设置状态：

```go
err := ntrace.Do(ctx, "db-query", func(ctx context.Context) error {
    return db.Query(ctx, ...)
})
```

### 4. 日志关联 Trace

配合 [nova-log](https://github.com/china-wanxiang-blockchain/nova-log) 自动注入 `trace_id` 和 `span_id`：

```go
ntrace.WithTrace(ctx).Info("processing request")
// 输出: {"msg":"processing request","trace_id":"xxx","span_id":"yyy"}
```

## 配置说明

| 字段 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `service_name` | string | `unknown-service` | 服务名称（必填） |
| `env` | string | `prod` | 运行环境 |
| `endpoint` | string | `localhost:4317` | OTLP 接收端地址 |
| `protocol` | string | `grpc` | 导出协议：`grpc` 或 `http` |
| `insecure` | bool | `true` | 是否使用不安全连接（无 TLS） |
| `headers` | map | - | 附加到导出请求的 HTTP 头 |
| `sampler` | string | `parent-based` | 采样器类型 |
| `sampling_ratio` | float64 | `1.0` | 采样比率（仅 ratio 模式有效，范围 [0, 1]） |
| `enabled` | bool | `true` | 是否启用追踪 |

### 采样器类型

| 值 | 说明 |
|----|------|
| `always` | 全量采样 |
| `never` | 不采样 |
| `ratio` | 按比例采样，配合 `sampling_ratio` 使用 |
| `parent-based` | 基于父 Span 决定（默认，根 Span 按 100% 采样） |

### 禁用模式

当 `enabled = false` 或 `endpoint` 为空时，使用 Noop Tracer，所有操作零开销。

## API 概览

### Provider 管理

| 函数 | 说明 |
|------|------|
| `Init(cfg *Config) (*TracerProvider, error)` | 初始化 TracerProvider |
| `GetTracer() trace.Tracer` | 获取全局 Tracer |
| `Shutdown(ctx context.Context) error` | 关闭全局 Provider |

### Span 操作

| 函数 | 说明 |
|------|------|
| `StartSpan(ctx, name, ...opts)` | 创建并启动 Span |
| `EndSpan(span)` | 结束 Span |
| `SetSpanAttributes(span, ...attrs)` | 设置 Span 属性 |
| `SetSpanStatus(span, code, desc)` | 设置 Span 状态 |
| `RecordError(span, err, ...opts)` | 记录错误 |
| `AddSpanEvent(span, name, ...attrs)` | 添加事件 |
| `Do(ctx, name, fn, ...opts)` | 便捷执行模式，自动管理 Span 生命周期 |

### 上下文查询

| 函数 | 说明 |
|------|------|
| `SpanFromContext(ctx)` | 获取当前 Span |
| `SpanContextFromContext(ctx)` | 获取 SpanContext |
| `TraceID(ctx)` | 获取 TraceID 字符串 |
| `SpanID(ctx)` | 获取 SpanID 字符串 |
| `HasSpan(ctx)` | 判断是否存在有效 Span |
| `IsSampled(ctx)` | 判断 Span 是否被采样 |

### 属性构造

| 函数 | 说明 |
|------|------|
| `StringAttr(k, v)` | 字符串属性 |
| `IntAttr(k, v)` | 整数属性 |
| `Int64Attr(k, v)` | int64 属性 |
| `Float64Attr(k, v)` | float64 属性 |
| `BoolAttr(k, v)` | 布尔属性 |

### 日志关联

| 函数 | 说明 |
|------|------|
| `WithTrace(ctx)` | 返回带 trace 字段的 Logger（基于全局 Logger） |
| `WrapLogger(logger, ctx)` | 用 trace context 包装指定 Logger |

## 完整示例

```go
package main

import (
	"context"
	"log"

	"github.com/china-wanxiang-blockchain/nova-log/pkg/nlog"
	ntrace "github.com/china-wanxiang-blockchain/nova-trace/pkg/ntrace"
	"go.opentelemetry.io/otel/codes"
)

func main() {
	// 初始化
	cfg := &app.Trace
	cfg.ServiceName = app.ServiceName

	tp, err := ntrace.Init(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer tp.Shutdown(context.Background())

	ctx := context.Background()

	// 使用 Do 便捷模式
	err = ntrace.Do(ctx, "process-order", func(ctx context.Context) error {
		ntrace.WithTrace(ctx).Info("start processing")

		// 子 Span
		err := ntrace.Do(ctx, "query-db", func(ctx context.Context) error {
			ntrace.SetSpanAttributes(ntrace.SpanFromContext(ctx),
				ntrace.StringAttr("db.table", "orders"),
			)
			return nil
		})
		return err
	})

	ntrace.WithTrace(ctx).WithFields(nlog.Field{Key:"test",Value:"test"}).Info("test")

	if err != nil {
		log.Printf("order failed: %v", err)
	}
}
```

## License

Licensed under the [Apache License, Version 2.0](LICENSE). See [NOTICE](NOTICE) for attribution.
