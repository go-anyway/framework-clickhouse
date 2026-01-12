// Copyright 2025 zampo.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// @contact  zampo3380@gmail.com

package clickhouse

import (
	"context"
	"time"

	"github.com/go-anyway/framework-log"
	pkgtrace "github.com/go-anyway/framework-trace"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

// executeWithTrace 带追踪的操作执行包装器
// 统一处理日志、追踪等横切关注点
func executeWithTrace(
	ctx context.Context,
	operation string,
	query string,
	enableTrace bool,
	handler func(context.Context) error,
) error {
	startTime := time.Now()

	// 创建追踪 span
	var span trace.Span
	if enableTrace {
		ctx, span = pkgtrace.StartSpan(ctx, "clickhouse.operation",
			trace.WithAttributes(
				attribute.String("db.system", "clickhouse"),
				attribute.String("db.operation", operation),
				attribute.String("db.statement", query),
			),
		)
		defer span.End()
	}

	// 执行操作
	err := handler(ctx)
	duration := time.Since(startTime)

	// 处理结果
	if err != nil {
		log.FromContext(ctx).Error("ClickHouse operation failed",
			zap.String("operation", operation),
			zap.String("query", query),
			zap.Duration("duration", duration),
			zap.Error(err),
		)

		// 更新追踪状态
		if enableTrace && span != nil {
			span.SetStatus(codes.Error, err.Error())
			span.RecordError(err)
			span.SetAttributes(
				attribute.String("db.status", "error"),
				attribute.String("db.error", err.Error()),
			)
		}
	} else {
		log.FromContext(ctx).Debug("ClickHouse operation success",
			zap.String("operation", operation),
			zap.String("query", query),
			zap.Duration("duration", duration),
		)

		// 更新追踪状态
		if enableTrace && span != nil {
			span.SetStatus(codes.Ok, "")
			span.SetAttributes(
				attribute.String("db.status", "success"),
				attribute.Float64("db.duration_ms", float64(duration.Milliseconds())),
			)
		}
	}

	return err
}

// queryWithTrace 带追踪的查询操作包装器
func queryWithTrace(
	ctx context.Context,
	operation string,
	query string,
	enableTrace bool,
	handler func(context.Context) (driver.Rows, error),
) (driver.Rows, error) {
	startTime := time.Now()
	var zero driver.Rows

	// 创建追踪 span
	var span trace.Span
	if enableTrace {
		ctx, span = pkgtrace.StartSpan(ctx, "clickhouse.operation",
			trace.WithAttributes(
				attribute.String("db.system", "clickhouse"),
				attribute.String("db.operation", operation),
				attribute.String("db.statement", query),
			),
		)
		defer span.End()
	}

	// 执行操作
	rows, err := handler(ctx)
	duration := time.Since(startTime)

	// 处理结果
	if err != nil {
		log.FromContext(ctx).Error("ClickHouse operation failed",
			zap.String("operation", operation),
			zap.String("query", query),
			zap.Duration("duration", duration),
			zap.Error(err),
		)

		// 更新追踪状态
		if enableTrace && span != nil {
			span.SetStatus(codes.Error, err.Error())
			span.RecordError(err)
			span.SetAttributes(
				attribute.String("db.status", "error"),
				attribute.String("db.error", err.Error()),
			)
		}

		return zero, err
	}

	log.FromContext(ctx).Debug("ClickHouse operation success",
		zap.String("operation", operation),
		zap.String("query", query),
		zap.Duration("duration", duration),
	)

	// 更新追踪状态
	if enableTrace && span != nil {
		span.SetStatus(codes.Ok, "")
		span.SetAttributes(
			attribute.String("db.status", "success"),
			attribute.Float64("db.duration_ms", float64(duration.Milliseconds())),
		)
	}

	return rows, nil
}

// insertWithTrace 带追踪的插入操作包装器
func insertWithTrace(
	ctx context.Context,
	table string,
	rowCount int,
	enableTrace bool,
	handler func(context.Context) error,
) error {
	startTime := time.Now()

	// 创建追踪 span
	var span trace.Span
	if enableTrace {
		ctx, span = pkgtrace.StartSpan(ctx, "clickhouse.insert",
			trace.WithAttributes(
				attribute.String("db.system", "clickhouse"),
				attribute.String("db.operation", "insert"),
				attribute.String("db.name", table),
				attribute.Int("db.row_count", rowCount),
			),
		)
		defer span.End()
	}

	// 执行操作
	err := handler(ctx)
	duration := time.Since(startTime)

	// 处理结果
	if err != nil {
		log.FromContext(ctx).Error("ClickHouse insert failed",
			zap.String("table", table),
			zap.Int("row_count", rowCount),
			zap.Duration("duration", duration),
			zap.Error(err),
		)

		// 更新追踪状态
		if enableTrace && span != nil {
			span.SetStatus(codes.Error, err.Error())
			span.RecordError(err)
			span.SetAttributes(
				attribute.String("db.status", "error"),
				attribute.String("db.error", err.Error()),
			)
		}
	} else {
		log.FromContext(ctx).Info("ClickHouse insert success",
			zap.String("table", table),
			zap.Int("row_count", rowCount),
			zap.Duration("duration", duration),
		)

		// 更新追踪状态
		if enableTrace && span != nil {
			span.SetStatus(codes.Ok, "")
			span.SetAttributes(
				attribute.String("db.status", "success"),
				attribute.Float64("db.duration_ms", float64(duration.Milliseconds())),
			)
		}
	}

	return err
}
