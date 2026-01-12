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
	"fmt"
	"time"

	pkgConfig "github.com/go-anyway/framework-config"
)

// Config ClickHouse 配置结构体（用于从配置文件创建）
type Config struct {
	Enabled         bool               `yaml:"enabled" env:"CLICKHOUSE_ENABLED" default:"true"`
	Host            string             `yaml:"host" env:"CLICKHOUSE_HOST" default:"localhost"`
	Port            int                `yaml:"port" env:"CLICKHOUSE_PORT" default:"9000"`
	Database        string             `yaml:"database" env:"CLICKHOUSE_DATABASE" required:"true"`
	Username        string             `yaml:"username" env:"CLICKHOUSE_USERNAME" required:"true"`
	Password        string             `yaml:"password" env:"CLICKHOUSE_PASSWORD" required:"true"`
	EnableTLS       bool               `yaml:"enable_tls" env:"CLICKHOUSE_ENABLE_TLS" default:"false"`
	DialTimeout     pkgConfig.Duration `yaml:"dial_timeout" env:"CLICKHOUSE_DIAL_TIMEOUT" default:"30s"`
	ReadTimeout     pkgConfig.Duration `yaml:"read_timeout" env:"CLICKHOUSE_READ_TIMEOUT" default:"30s"`
	WriteTimeout    pkgConfig.Duration `yaml:"write_timeout" env:"CLICKHOUSE_WRITE_TIMEOUT" default:"30s"`
	MaxOpenConns    int                `yaml:"max_open_conns" env:"CLICKHOUSE_MAX_OPEN_CONNS" default:"100"`
	MaxIdleConns    int                `yaml:"max_idle_conns" env:"CLICKHOUSE_MAX_IDLE_CONNS" default:"10"`
	ConnMaxLifetime pkgConfig.Duration `yaml:"conn_max_lifetime" env:"CLICKHOUSE_CONN_MAX_LIFETIME" default:"1h"`
	EnableTrace     bool               `yaml:"enable_trace" env:"CLICKHOUSE_ENABLE_TRACE" default:"true"`
}

// Validate 验证 ClickHouse 配置
func (c *Config) Validate() error {
	if c == nil {
		return fmt.Errorf("clickhouse config cannot be nil")
	}
	if !c.Enabled {
		return nil // 如果未启用，不需要验证
	}
	if c.Database == "" {
		return fmt.Errorf("clickhouse database is required")
	}
	if c.Username == "" {
		return fmt.Errorf("clickhouse username is required")
	}
	if c.Password == "" {
		return fmt.Errorf("clickhouse password is required")
	}
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("clickhouse port must be between 1 and 65535, got %d", c.Port)
	}
	if c.MaxOpenConns < 1 {
		return fmt.Errorf("clickhouse max_open_conns must be greater than 0, got %d", c.MaxOpenConns)
	}
	if c.MaxIdleConns < 0 {
		return fmt.Errorf("clickhouse max_idle_conns must be non-negative, got %d", c.MaxIdleConns)
	}
	return nil
}

// ToOptions 转换为 Options
func (c *Config) ToOptions() (*Options, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if !c.Enabled {
		return nil, fmt.Errorf("clickhouse is not enabled")
	}

	dialTimeout := c.DialTimeout.Duration()
	if dialTimeout == 0 {
		dialTimeout = 30 * time.Second
	}
	readTimeout := c.ReadTimeout.Duration()
	if readTimeout == 0 {
		readTimeout = 30 * time.Second
	}
	writeTimeout := c.WriteTimeout.Duration()
	if writeTimeout == 0 {
		writeTimeout = 30 * time.Second
	}
	connMaxLifetime := c.ConnMaxLifetime.Duration()
	if connMaxLifetime == 0 {
		connMaxLifetime = 1 * time.Hour
	}

	return &Options{
		Host:            c.Host,
		Port:            c.Port,
		Database:        c.Database,
		Username:        c.Username,
		Password:        c.Password,
		DialTimeout:     dialTimeout,
		ReadTimeout:     readTimeout,
		WriteTimeout:    writeTimeout,
		MaxOpenConns:    c.MaxOpenConns,
		MaxIdleConns:    c.MaxIdleConns,
		ConnMaxLifetime: connMaxLifetime,
		EnableTLS:       c.EnableTLS,
		EnableTrace:     c.EnableTrace,
	}, nil
}

// DialTimeoutDuration 返回 time.Duration 类型的 DialTimeout
func (c *Config) DialTimeoutDuration() time.Duration {
	return c.DialTimeout.Duration()
}

// ReadTimeoutDuration 返回 time.Duration 类型的 ReadTimeout
func (c *Config) ReadTimeoutDuration() time.Duration {
	return c.ReadTimeout.Duration()
}

// WriteTimeoutDuration 返回 time.Duration 类型的 WriteTimeout
func (c *Config) WriteTimeoutDuration() time.Duration {
	return c.WriteTimeout.Duration()
}

// ConnMaxLifetimeDuration 返回 time.Duration 类型的 ConnMaxLifetime
func (c *Config) ConnMaxLifetimeDuration() time.Duration {
	return c.ConnMaxLifetime.Duration()
}

// Options 结构体定义了 ClickHouse 连接器的配置选项（内部使用）
type Options struct {
	Host            string        // ClickHouse 主机地址
	Port            int           // ClickHouse 端口
	Database        string        // 数据库名
	Username        string        // 用户名
	Password        string        // 密码
	DialTimeout     time.Duration // 连接超时
	ReadTimeout     time.Duration // 读取超时
	WriteTimeout    time.Duration // 写入超时
	MaxOpenConns    int           // 最大打开连接数
	MaxIdleConns    int           // 最大空闲连接数
	ConnMaxLifetime time.Duration // 连接最大生存时间
	EnableTLS       bool          // 是否启用 TLS
	EnableTrace     bool          // 是否启用查询追踪，用于记录查询执行时间
}
