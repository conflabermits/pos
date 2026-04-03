package middleware

import (
	"log/slog"
	"net/http"
)

func LogRequest(r *http.Request, delayMs int, targetURL string) {
	slog.Info("processing request",
		"method", r.Method,
		"path", r.URL.Path,
		"delay_ms", delayMs,
		"target_url", targetURL,
	)
}

func LogProxyError(err error, targetURL string) {
	slog.Error("error proxying request",
		"error", err.Error(),
		"target_url", targetURL,
	)
}
