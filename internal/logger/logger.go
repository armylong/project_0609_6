package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type LogLevel int

const (
	LogLevelDebug LogLevel = iota
	LogLevelInfo
	LogLevelWarn
	LogLevelError
)

type Logger struct {
	level      LogLevel
	fileLogger *log.Logger
	consoleLogger *log.Logger
	file       *os.File
	mu         sync.Mutex
}

var defaultLogger *Logger

func Init(level string, logDir string) {
	lvl := LogLevelInfo
	switch level {
	case "debug":
		lvl = LogLevelDebug
	case "warn":
		lvl = LogLevelWarn
	case "error":
		lvl = LogLevelError
	}

	if logDir == "" {
		logDir = "data/logs"
	}

	os.MkdirAll(logDir, 0755)

	logFile := filepath.Join(logDir, fmt.Sprintf("scheduler_%s.log", time.Now().Format("2006-01-02")))

	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Printf("无法打开日志文件: %v，仅使用控制台输出", err)
		defaultLogger = &Logger{
			level:          lvl,
			consoleLogger:  log.New(os.Stdout, "", log.LstdFlags),
		}
		return
	}

	defaultLogger = &Logger{
		level:          lvl,
		fileLogger:     log.New(io.MultiWriter(os.Stdout, file), "", log.LstdFlags),
		consoleLogger:  log.New(os.Stdout, "", log.LstdFlags),
		file:           file,
	}
}

func Close() {
	if defaultLogger != nil && defaultLogger.file != nil {
		defaultLogger.file.Close()
	}
}

func Debug(format string, args ...interface{}) {
	if defaultLogger != nil && defaultLogger.level <= LogLevelDebug {
		defaultLogger.log("DEBUG", format, args...)
	}
}

func Info(format string, args ...interface{}) {
	if defaultLogger != nil && defaultLogger.level <= LogLevelInfo {
		defaultLogger.log("INFO", format, args...)
	}
}

func Warn(format string, args ...interface{}) {
	if defaultLogger != nil && defaultLogger.level <= LogLevelWarn {
		defaultLogger.log("WARN", format, args...)
	}
}

func Error(format string, args ...interface{}) {
	if defaultLogger != nil && defaultLogger.level <= LogLevelError {
		defaultLogger.log("ERROR", format, args...)
	}
}

func (l *Logger) log(level, format string, args ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()

	msg := fmt.Sprintf("[%s] %s", level, fmt.Sprintf(format, args...))

	if l.fileLogger != nil {
		l.fileLogger.Println(msg)
	} else {
		l.consoleLogger.Println(msg)
	}
}

func RotateLogs(logDir string, maxAge int) error {
	if logDir == "" {
		logDir = "data/logs"
	}

	entries, err := os.ReadDir(logDir)
	if err != nil {
		return err
	}

	cutoff := time.Now().AddDate(0, 0, -maxAge)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		if info.ModTime().Before(cutoff) {
			filePath := filepath.Join(logDir, entry.Name())
			os.Remove(filePath)
			log.Printf("已删除旧日志: %s", filePath)
		}
	}

	return nil
}
