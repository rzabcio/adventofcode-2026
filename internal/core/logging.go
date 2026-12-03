package core

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"gopkg.in/natefinch/lumberjack.v2"
)

type Logger struct {
	file    *log.Logger
	console *log.Logger
	debug   bool
	fileObj io.Closer
}

func NewLogger(path string, debug bool, console io.Writer) (*Logger, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create log directory: %w", err)
	}
	file := &lumberjack.Logger{
		Filename:   path,
		MaxSize:    10,
		MaxBackups: 3,
		MaxAge:     30,
		Compress:   true,
	}

	return &Logger{
		file:    log.New(file, "", log.Ldate|log.Ltime|log.Lmicroseconds),
		console: log.New(console, "", 0),
		debug:   debug,
		fileObj: file,
	}, nil
}

func (l *Logger) Close() error {
	return l.fileObj.Close()
}

func (l *Logger) Debug(message string) {
	l.write("DEBUG", message)
}

func (l *Logger) Info(message string) {
	l.write("INFO ", message)
}

func (l *Logger) Warn(message string) {
	l.write("WARN ", message)
}

func (l *Logger) Error(message string) {
	l.write("ERROR", message)
}

func (l *Logger) write(level, message string) {
	l.file.Printf("%s %s", level, message)
	if l.debug || level == "INFO " {
		l.console.Print(message)
	}
}
