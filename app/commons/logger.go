package commons

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

type Logger struct {
	logger *logrus.Logger
	once   sync.Once
}

func GetLogger(logFile string, logLevel logrus.Level) *Logger {
	l := &Logger{}
	l.initLogger(logFile, logLevel)
	return l
}

func (l *Logger) initLogger(logFile string, logLevel logrus.Level) {
	l.once.Do(func() {
		logDir := filepath.Dir(logFile)
		if err := os.MkdirAll(logDir, 0755); err != nil {
			fmt.Printf("Failed to create log directory: %v\n", err)
			os.Exit(1)
		}

		rotateWriter := &lumberjack.Logger{
			Filename:   logFile,
			MaxSize:    50,
			MaxBackups: 7,
			MaxAge:     7,
			Compress:   true,
			LocalTime:  true,
		}

		l.logger = &logrus.Logger{
			Out: rotateWriter,
			Formatter: &logrus.TextFormatter{
				ForceColors:     false,
				FullTimestamp:   true,
				TimestampFormat: "2006-01-02 15:04:05",
			},
			Hooks: make(logrus.LevelHooks),
			Level: logLevel,
		}
	})
}

func (l *Logger) Debug(args ...interface{}) {
	l.logger.Debug(args...)
}

func (l *Logger) Debugf(line string, args ...interface{}) {
	l.logger.Debugf(line, args...)
}

func (l *Logger) Info(args ...interface{}) {
	l.logger.Info(args...)
}

func (l *Logger) Infof(line string, args ...interface{}) {
	l.logger.Infof(line, args...)
}

func (l *Logger) Warn(args ...interface{}) {
	l.logger.Warn(args...)
}

func (l *Logger) Warnf(line string, args ...interface{}) {
	l.logger.Warnf(line, args...)
}

func (l *Logger) Error(args ...interface{}) {
	l.logger.Error(args...)
}

func (l *Logger) Errorf(line string, args ...interface{}) {
	l.logger.Errorf(line, args...)
}

func (l *Logger) Fatal(args ...interface{}) {
	l.logger.Fatal(args...)
}

func (l *Logger) Fatalf(line string, args ...interface{}) {
	l.logger.Fatalf(line, args...)
}

func (l *Logger) Panic(args ...interface{}) {
	l.logger.Panic(args...)
}

func (l *Logger) Panicf(line string, args ...interface{}) {
	l.logger.Panicf(line, args...)
}

func (l *Logger) WithError(err error) *logrus.Entry {
	return l.logger.WithError(err)
}

func (l *Logger) WithFields(fields logrus.Fields) *logrus.Entry {
	return l.logger.WithFields(fields)
}

func (l *Logger) ErrorWithFields(fields logrus.Fields, msg string) {
	l.logger.WithFields(fields).Error(msg)
}