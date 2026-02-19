package logger

import (
	"encoding/json"
	"log"
	"time"
)

type Logger struct {
	service string
}

func New(service string) *Logger {
	return &Logger{service: service}
}

func (l *Logger) Info(message string, fields map[string]any) {
	l.log("info", message, fields)
}

func (l *Logger) Error(message string, fields map[string]any) {
	l.log("error", message, fields)
}

func (l *Logger) log(level, message string, fields map[string]any) {
	m := map[string]any{
		"ts":      time.Now().UTC().Format(time.RFC3339Nano),
		"level":   level,
		"service": l.service,
		"message": message,
	}
	for k, v := range fields {
		m[k] = v
	}
	b, _ := json.Marshal(m)
	log.Println(string(b))
}

