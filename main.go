package main

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"pos/middleware"
)

var maxDelayMs = 300000 // 300 seconds configurable limit

func main() {
	// Configure JSON logger by default
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	http.Handle("/metrics", promhttp.Handler())
	http.HandleFunc("/", handler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:    ":" + port,
		Handler: nil, // DefaultServeMux
	}

	go func() {
		slog.Info("starting server", "port", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		slog.Error("server shutdown error", "error", err)
	}
	slog.Info("server stopped")
}

func handler(w http.ResponseWriter, r *http.Request) {
	delayStr := r.Header.Get("delay")
	returnURLStr := r.Header.Get("return")

	if returnURLStr == "" {
		http.Error(w, "missing 'return' header", http.StatusBadRequest)
		middleware.RecordMetrics(http.StatusBadRequest, 0)
		return
	}

	targetURL, err := url.Parse(returnURLStr)
	if err != nil || targetURL.Scheme == "" || targetURL.Host == "" {
		http.Error(w, "invalid 'return' header URL", http.StatusBadRequest)
		middleware.RecordMetrics(http.StatusBadRequest, 0)
		return
	}

	delayMs := 0
	if delayStr != "" {
		if parsedDelay, err := strconv.Atoi(delayStr); err == nil {
			delayMs = parsedDelay
			if delayMs < 0 {
				delayMs = 0
			}
			if delayMs > maxDelayMs {
				delayMs = maxDelayMs
			}
		}
	}

	middleware.LogRequest(r, delayMs, returnURLStr)

	delayDuration := time.Duration(delayMs) * time.Millisecond
	time.Sleep(delayDuration)

	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.Host = targetURL.Host
		req.Header.Set("X-POS-Delay-Applied", "true")
	}

	proxy.ModifyResponse = func(resp *http.Response) error {
		middleware.RecordMetrics(resp.StatusCode, delayDuration)
		return nil
	}

	proxy.ErrorHandler = func(rw http.ResponseWriter, req *http.Request, err error) {
		middleware.LogProxyError(err, returnURLStr)
		middleware.RecordError()
		http.Error(rw, "proxy error", http.StatusBadGateway)
		middleware.RecordMetrics(http.StatusBadGateway, delayDuration)
	}

	proxy.ServeHTTP(w, r)
}
