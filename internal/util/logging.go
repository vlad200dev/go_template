package util

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"time"
)

type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
)

// ANSI-коды для цвета
var (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorCyan   = "\033[36m"
)

type Logger interface {
	Debug(msg string, args ...interface{})
	Info(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	SetLevel(level LogLevel)
}

type simpleLogger struct {
	out   io.Writer
	err   io.Writer
	level LogLevel
}

func NewLogger(level LogLevel) Logger {
	return &simpleLogger{
		out:   os.Stdout,
		err:   os.Stderr,
		level: level,
	}
}

func (l *simpleLogger) SetLevel(level LogLevel) {
	l.level = level
}

func (l *simpleLogger) log(level LogLevel, prefix string, color string, msg string, args ...interface{}) {
	if level < l.level {
		return
	}
	now := time.Now().Format("2006-01-02 15:04:05")
	_, file, line, ok := runtime.Caller(2)
	location := ""
	if ok {
		parts := strings.Split(file, "/")
		location = fmt.Sprintf("%s:%d", parts[len(parts)-1], line)
	}

	body := fmt.Sprintf(msg, args...)
	writer := l.out
	if level >= ERROR {
		writer = l.err
	}

	fmt.Fprintf(writer, "%s[%s] %s%-5s%s %s – %s\n", color, now, color, prefix, colorReset, body, location)
}

func (l *simpleLogger) Debug(msg string, args ...interface{}) {
	l.log(DEBUG, "DEBUG", colorCyan, msg, args...)
}

func (l *simpleLogger) Info(msg string, args ...interface{}) {
	l.log(INFO, "INFO", colorBlue, msg, args...)
}

func (l *simpleLogger) Warn(msg string, args ...interface{}) {
	l.log(WARN, "WARN", colorYellow, msg, args...)
}

func (l *simpleLogger) Error(msg string, args ...interface{}) {
	l.log(ERROR, "ERROR", colorRed, msg, args...)
}
