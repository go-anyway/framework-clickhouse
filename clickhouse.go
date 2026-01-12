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
	"database/sql"
	"fmt"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	_ "github.com/ClickHouse/clickhouse-go/v2/lib/driver" // 注册 database/sql 驱动
)

// ClickHouseClient ClickHouse 客户端接口，包含连接
type ClickHouseClient struct {
	conn        driver.Conn
	db          *sql.DB
	EnableTrace bool // 是否启用追踪
}

// NewClickHouse 根据给定的选项创建一个新的 ClickHouse 客户端实例
func NewClickHouse(opts *Options) (*ClickHouseClient, error) {
	if opts == nil {
		return nil, fmt.Errorf("clickhouse options cannot be nil")
	}

	if opts.Host == "" {
		return nil, fmt.Errorf("clickhouse host cannot be empty")
	}
	if opts.Port == 0 {
		opts.Port = 9000 // 默认端口
	}
	if opts.Database == "" {
		return nil, fmt.Errorf("clickhouse database cannot be empty")
	}

	// 构建连接选项
	connOptions := &clickhouse.Options{
		Addr: []string{fmt.Sprintf("%s:%d", opts.Host, opts.Port)},
		Auth: clickhouse.Auth{
			Database: opts.Database,
			Username: opts.Username,
			Password: opts.Password,
		},
		DialTimeout: opts.DialTimeout,
		ReadTimeout: opts.ReadTimeout,
	}

	// 创建连接
	conn, err := clickhouse.Open(connOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to clickhouse: %w", err)
	}

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), opts.DialTimeout)
	defer cancel()
	if err := conn.Ping(ctx); err != nil {
		_ = conn.Close() // 忽略关闭错误，因为连接已失败
		return nil, fmt.Errorf("failed to ping clickhouse: %w", err)
	}

	// 创建 sql.DB（用于兼容 database/sql 接口）
	dsn := fmt.Sprintf("clickhouse://%s:%s@%s:%d/%s", opts.Username, opts.Password, opts.Host, opts.Port, opts.Database)
	if opts.EnableTLS {
		dsn += "?secure=true"
	}
	db, err := sql.Open("clickhouse", dsn)
	if err != nil {
		_ = conn.Close() // 忽略关闭错误
		return nil, fmt.Errorf("failed to open sql connection: %w", err)
	}

	// 配置连接池
	if opts.MaxOpenConns > 0 {
		db.SetMaxOpenConns(opts.MaxOpenConns)
	}
	if opts.MaxIdleConns > 0 {
		db.SetMaxIdleConns(opts.MaxIdleConns)
	}
	if opts.ConnMaxLifetime > 0 {
		db.SetConnMaxLifetime(opts.ConnMaxLifetime)
	}

	client := &ClickHouseClient{
		conn:        conn,
		db:          db,
		EnableTrace: opts.EnableTrace,
	}

	return client, nil
}

// Close 关闭 ClickHouse 客户端连接
func (c *ClickHouseClient) Close() error {
	var errs []error

	if c.db != nil {
		if err := c.db.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close sql connection: %w", err))
		}
	}

	if c.conn != nil {
		if err := c.conn.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close clickhouse connection: %w", err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("errors closing clickhouse client: %v", errs)
	}

	return nil
}

// GetConn 获取原生连接（用于高级操作）
func (c *ClickHouseClient) GetConn() driver.Conn {
	return c.conn
}

// GetDB 获取 sql.DB 连接（用于兼容 database/sql 接口）
func (c *ClickHouseClient) GetDB() *sql.DB {
	return c.db
}

// Ping 测试连接
func (c *ClickHouseClient) Ping(ctx context.Context) error {
	return c.conn.Ping(ctx)
}

// Exec 执行 SQL 语句（不返回结果集，自动处理追踪）
func (c *ClickHouseClient) Exec(ctx context.Context, query string, args ...interface{}) error {
	return executeWithTrace(
		ctx,
		"exec",
		query,
		c.EnableTrace,
		func(ctx context.Context) error {
			return c.conn.Exec(ctx, query, args...)
		},
	)
}

// Query 执行查询并返回结果（自动处理追踪）
func (c *ClickHouseClient) Query(ctx context.Context, query string, args ...interface{}) (driver.Rows, error) {
	return queryWithTrace(
		ctx,
		"query",
		query,
		c.EnableTrace,
		func(ctx context.Context) (driver.Rows, error) {
			return c.conn.Query(ctx, query, args...)
		},
	)
}

// QueryRow 执行查询并返回单行结果
func (c *ClickHouseClient) QueryRow(ctx context.Context, query string, args ...interface{}) driver.Row {
	// QueryRow 不返回错误，所以不使用包装函数
	// 如果需要追踪，可以在调用方处理
	return c.conn.QueryRow(ctx, query, args...)
}

// Insert 插入数据（自动处理追踪）
func (c *ClickHouseClient) Insert(ctx context.Context, table string, columns []string, rows [][]interface{}) error {
	return insertWithTrace(
		ctx,
		table,
		len(rows),
		c.EnableTrace,
		func(ctx context.Context) error {
			batch, err := c.conn.PrepareBatch(ctx, fmt.Sprintf("INSERT INTO %s (%s)", table, joinColumns(columns)))
			if err != nil {
				return fmt.Errorf("failed to prepare batch: %w", err)
			}

			for _, row := range rows {
				if err := batch.Append(row...); err != nil {
					return fmt.Errorf("failed to append row: %w", err)
				}
			}

			return batch.Send()
		},
	)
}

// joinColumns 将列名数组连接成字符串
func joinColumns(columns []string) string {
	if len(columns) == 0 {
		return ""
	}
	result := columns[0]
	for i := 1; i < len(columns); i++ {
		result += ", " + columns[i]
	}
	return result
}
