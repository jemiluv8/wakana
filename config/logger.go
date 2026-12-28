package config

import (
	"log/slog"
	"net/http"
	"os"
)

type Logger struct {
	*slog.Logger
}

func Log() *Logger {
	return &Logger{Logger: slog.Default()}
}

func (l *Logger) Fatal(msg string, args ...any) {
	l.Error(msg, args...)
	os.Exit(1)
}

func (l *Logger) Request(r *http.Request) *slog.Logger {
	if uid := getPrincipal(r); uid != "" {
		return l.With(slog.Group("user", slog.String("id", uid)))
	}
	return l.Logger
}

func getPrincipal(r *http.Request) string {
	type principalIdentityGetter interface {
		GetPrincipalIdentity() string
	}

	if p := r.Context().Value("principal"); p != nil {
		return p.(principalIdentityGetter).GetPrincipalIdentity()
	}
	return ""
}
