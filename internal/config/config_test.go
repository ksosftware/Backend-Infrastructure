package config

import (
	"os"
	"testing"
)

func TestDSN(t *testing.T) {
	cfg := DatabaseConfig{
		Host:     "localhost",
		Port:     "5432",
		User:     "postgres",
		Password: "secret",
		Name:     "testdb",
		SSLMode:  "disable",
	}

	dsn := cfg.DSN()

	expected := "host=localhost user=postgres password=secret dbname=testdb port=5432 sslmode=disable TimeZone=Europe/Istanbul"
	if dsn != expected {
		t.Errorf("beklenen DSN:\n%s\ngelen:\n%s", expected, dsn)
	}
}

func TestLoad_WithEnvVars(t *testing.T) {
	os.Setenv("APP_NAME", "test-app")
	os.Setenv("APP_ENV", "test")
	os.Setenv("APP_PORT", "4000")
	defer func() {
		os.Unsetenv("APP_NAME")
		os.Unsetenv("APP_ENV")
		os.Unsetenv("APP_PORT")
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load hatası: %v", err)
	}

	if cfg.App.Name != "test-app" {
		t.Errorf("beklenen APP_NAME 'test-app', gelen '%s'", cfg.App.Name)
	}
	if cfg.App.Env != "test" {
		t.Errorf("beklenen APP_ENV 'test', gelen '%s'", cfg.App.Env)
	}
	if cfg.App.Port != "4000" {
		t.Errorf("beklenen APP_PORT '4000', gelen '%s'", cfg.App.Port)
	}
}

func TestLoad_Defaults(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load hatası: %v", err)
	}

	if cfg.Database.Host == "" {
		t.Error("Database.Host boş olmamalı")
	}
	if cfg.Redis.Port == "" {
		t.Error("Redis.Port boş olmamalı")
	}
	if cfg.Rate.Max == 0 {
		t.Error("Rate.Max 0 olmamalı")
	}
}

func TestConfigStructFields(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load hatası: %v", err)
	}

	if cfg.JWT.AccessExpiryMinutes == 0 {
		t.Error("JWT AccessExpiryMinutes 0 olmamalı")
	}
	if cfg.JWT.RefreshExpiryDays == 0 {
		t.Error("JWT RefreshExpiryDays 0 olmamalı")
	}
}
