package logger

import (
	"log"
	"os"
)

type Logger struct {
	*log.Logger
}

func New() *Logger {
	return &Logger{
		Logger: log.New(os.Stdout, "SITE-MONITOR: ", log.Ldate|log.Ltime),
	}
}

func (l *Logger) Info(msg string) {
	l.Printf("INFO: %s", msg)
}

func (l *Logger) Error(msg string) {
	l.Printf("ERROR: %s", msg)
}

func (l *Logger) Debug(msg string) {
	l.Printf("DEBUG: %s", msg)
}