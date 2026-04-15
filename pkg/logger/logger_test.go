package logger

import (
	"sync"
	"testing"
)

func resetLogger() {
	once = sync.Once{}
	log = nil
}

func TestInit_Development(t *testing.T) {
	resetLogger()
	Init("development")
	if log == nil {
		t.Error("development logger nil olmamalı")
	}
}

func TestInit_Production(t *testing.T) {
	resetLogger()
	Init("production")
	if log == nil {
		t.Error("production logger nil olmamalı")
	}
}

func TestGet_AutoInit(t *testing.T) {
	resetLogger()
	l := Get()
	if l == nil {
		t.Error("Get() nil döndü")
	}
}

func TestLogFunctions(t *testing.T) {
	resetLogger()
	Init("development")

	Info("test info", "key", "value")
	Error("test error", "key", "value")
	Debug("test debug", "key", "value")
	Warn("test warn", "key", "value")
}

func TestSync(t *testing.T) {
	resetLogger()
	Init("development")
	Sync()
}

func TestSync_NilLogger(t *testing.T) {
	resetLogger()
	Sync()
}
