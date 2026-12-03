package core

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestLoggerConsoleShowsOnlyInfoByDefault(t *testing.T) {
	var console bytes.Buffer
	logger, err := NewLogger(t.TempDir()+"/aoc.log", false, &console)
	if err != nil {
		t.Fatal(err)
	}
	defer logger.Close()

	logger.Debug("debug message")
	logger.Info("info message")
	logger.Warn("warning message")

	if got := console.String(); got != "info message\n" {
		t.Fatalf("console output = %q, want only info message", got)
	}
}

func TestLoggerDebugShowsAllLevelsAndWritesFileMetadata(t *testing.T) {
	var console bytes.Buffer
	path := t.TempDir() + "/aoc.log"
	logger, err := NewLogger(path, true, &console)
	if err != nil {
		t.Fatal(err)
	}
	logger.Debug("debug message")
	logger.Info("info message")
	logger.Error("error message")
	if err := logger.Close(); err != nil {
		t.Fatal(err)
	}

	if got := console.String(); got != "debug message\ninfo message\nerror message\n" {
		t.Fatalf("console output = %q, want message-only output for all levels", got)
	}
	file, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	content := string(file)
	for _, expected := range []string{"DEBUG debug message", "INFO  info message", "ERROR error message"} {
		if !strings.Contains(content, expected) {
			t.Fatalf("log file does not contain %q: %s", expected, content)
		}
	}
}
