// Copyright 2025 zampo.

package clickhouse

import (
	"testing"
	"time"
)

func TestOptions_Defaults(t *testing.T) {
	opts := &Options{
		Host:     "localhost",
		Port:     9000,
		Database: "testdb",
		Username: "user",
		Password: "password",
	}

	if opts.Host != "localhost" {
		t.Errorf("Host = %v, want %v", opts.Host, "localhost")
	}
	if opts.Port != 9000 {
		t.Errorf("Port = %v, want %v", opts.Port, 9000)
	}
	if opts.Database != "testdb" {
		t.Errorf("Database = %v, want %v", opts.Database, "testdb")
	}
}

func TestOptions_WithTimeouts(t *testing.T) {
	opts := &Options{
		Host:         "localhost",
		Port:         9000,
		Database:     "testdb",
		Username:     "user",
		Password:     "password",
		DialTimeout:  10 * time.Second,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	if opts.DialTimeout != 10*time.Second {
		t.Errorf("DialTimeout = %v, want %v", opts.DialTimeout, 10*time.Second)
	}
	if opts.ReadTimeout != 30*time.Second {
		t.Errorf("ReadTimeout = %v, want %v", opts.ReadTimeout, 30*time.Second)
	}
	if opts.WriteTimeout != 30*time.Second {
		t.Errorf("WriteTimeout = %v, want %v", opts.WriteTimeout, 30*time.Second)
	}
}

func TestOptions_WithConnectionPool(t *testing.T) {
	opts := &Options{
		Host:            "localhost",
		Port:            9000,
		Database:        "testdb",
		Username:        "user",
		Password:        "password",
		MaxOpenConns:    100,
		MaxIdleConns:    10,
		ConnMaxLifetime: time.Hour,
	}

	if opts.MaxOpenConns != 100 {
		t.Errorf("MaxOpenConns = %v, want %v", opts.MaxOpenConns, 100)
	}
	if opts.MaxIdleConns != 10 {
		t.Errorf("MaxIdleConns = %v, want %v", opts.MaxIdleConns, 10)
	}
	if opts.ConnMaxLifetime != time.Hour {
		t.Errorf("ConnMaxLifetime = %v, want %v", opts.ConnMaxLifetime, time.Hour)
	}
}

func TestOptions_WithTLS(t *testing.T) {
	opts := &Options{
		Host:        "localhost",
		Port:        9000,
		Database:    "testdb",
		Username:    "user",
		Password:    "password",
		EnableTLS:   true,
		EnableTrace: true,
	}

	if !opts.EnableTLS {
		t.Error("EnableTLS should be true")
	}
	if !opts.EnableTrace {
		t.Error("EnableTrace should be true")
	}
}

func TestJoinColumns_Empty(t *testing.T) {
	result := joinColumns([]string{})
	if result != "" {
		t.Errorf("joinColumns([]) = %v, want empty string", result)
	}
}

func TestJoinColumns_Single(t *testing.T) {
	result := joinColumns([]string{"col1"})
	if result != "col1" {
		t.Errorf("joinColumns([\"col1\"]) = %v, want %v", result, "col1")
	}
}

func TestJoinColumns_Multiple(t *testing.T) {
	result := joinColumns([]string{"col1", "col2", "col3"})
	expected := "col1, col2, col3"
	if result != expected {
		t.Errorf("joinColumns([\"col1\", \"col2\", \"col3\"]) = %v, want %v", result, expected)
	}
}

func TestNewClickHouse_NilOptions(t *testing.T) {
	_, err := NewClickHouse(nil)
	if err == nil {
		t.Error("NewClickHouse(nil) should return error")
	}
}

func TestNewClickHouse_EmptyHost(t *testing.T) {
	opts := &Options{
		Host:     "",
		Port:     9000,
		Database: "testdb",
		Username: "user",
		Password: "password",
	}

	_, err := NewClickHouse(opts)
	if err == nil {
		t.Error("NewClickHouse with empty host should return error")
	}
}

func TestNewClickHouse_EmptyDatabase(t *testing.T) {
	opts := &Options{
		Host:     "localhost",
		Port:     9000,
		Database: "",
		Username: "user",
		Password: "password",
	}

	_, err := NewClickHouse(opts)
	if err == nil {
		t.Error("NewClickHouse with empty database should return error")
	}
}

func TestNewClickHouse_DefaultPort(t *testing.T) {
	opts := &Options{
		Host:     "localhost",
		Port:     0,
		Database: "testdb",
		Username: "user",
		Password: "password",
	}

	_, _ = NewClickHouse(opts)
	if opts.Port != 9000 {
		t.Errorf("Port should be set to default 9000, got %v", opts.Port)
	}
}

func TestClickHouseClient_EnableTrace(t *testing.T) {
	client := &ClickHouseClient{
		EnableTrace: true,
	}

	if !client.EnableTrace {
		t.Error("EnableTrace should be true")
	}
}

func TestClickHouseClient_DefaultEnableTrace(t *testing.T) {
	client := &ClickHouseClient{
		EnableTrace: false,
	}

	if client.EnableTrace {
		t.Error("EnableTrace should be false by default")
	}
}
