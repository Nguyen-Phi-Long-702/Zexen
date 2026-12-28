package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"zexen/internal/config"
	"zexen/internal/jobs"
	"zexen/internal/lib/apperror"
	"zexen/internal/lib/supabase"
	"zexen/internal/middleware"
	"zexen/internal/modules/auth"
	"zexen/internal/modules/feed"
	"zexen/internal/modules/social"
	"zexen/internal/modules/videos"
)

func main() {
	start := time.Now()
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if runtime.Version() != "go1.24.13" {
		slog.Error("unexpected compiler", "go", runtime.Version())
		os.Exit(1)
	}
	cfg, err := config.Load()
	if err != nil {
		slog.Error("invalid port")
		os.Exit(1)
	}
	if cfg.Key == "" {
		slog.Warn("database configuration unavailable")
	}
	s := server(cfg)
	listener, err := net.Listen("tcp", s.Addr)
	if err != nil {
		slog.Error("listen failed")
		os.Exit(1)
	}
	slog.Info("listening", "go", runtime.Version(), "startup_us", time.Since(start).Microseconds())
	root, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	dispatcher := jobs.New(cfg)
	handler := s.Handler
	s.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.ServeHTTP(w, r)
		if r.Pattern != "" && r.Pattern != "/" && r.URL.Path != "/api/v1/health" && r.URL.Path != "/api/v1/ready" {
			dispatcher.Trigger(false)
		}
	})
	dispatcher.Trigger(false)
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		<-root.Done()
		dispatcher.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if s.Shutdown(ctx) != nil {
			_ = s.Close()
		}
	}()
	if err := s.Serve(listener); err != http.ErrServerClosed {
		stop()
		<-stopped
		slog.Error("server stopped")
		os.Exit(1)
	}
	<-stopped
}

func server(cfg config.Config) *http.Server {
	mux := http.NewServeMux()
	limiter := middleware.NewLimiter()
	mux.HandleFunc("POST /api/v1/auth/register", auth.Email(cfg, limiter, true))
	mux.HandleFunc("POST /api/v1/auth/login", auth.Email(cfg, limiter, false))
	mux.HandleFunc("POST /api/v1/auth/challenge", auth.Challenge(cfg, limiter))
	mux.HandleFunc("POST /api/v1/auth/google", auth.Google(cfg, limiter))
	mux.HandleFunc("POST /api/v1/auth/refresh", auth.RefreshSession(cfg, limiter))
	mux.HandleFunc("POST /api/v1/auth/logout", auth.Logout(cfg))
	mux.HandleFunc("POST /api/v1/videos/upload", videos.Upload(cfg, limiter))
	mux.HandleFunc("GET /api/v1/uploads/{id}", videos.Status(cfg, limiter))
	comments := social.Comments(cfg, limiter)
	mux.HandleFunc("GET /api/v1/videos/{id}/comments", comments)
	mux.HandleFunc("POST /api/v1/videos/{id}/comments", comments)
	mux.HandleFunc("DELETE /api/v1/comments/{id}", comments)
	relation := social.Relation(cfg, limiter)
	for _, method := range []string{"PUT", "DELETE"} {
		mux.HandleFunc(method+" /api/v1/videos/{id}/like", relation)
		mux.HandleFunc(method+" /api/v1/users/{id}/follow", relation)
	}
	mux.HandleFunc("POST /api/v1/events", feed.Record(cfg, limiter))
	feed := videos.Feed(cfg, limiter)
	mux.HandleFunc("GET /api/v1/feed", feed)
	mux.HandleFunc("GET /api/v1/feed/popular", feed)
	manage := videos.Manage(cfg, limiter)
	mux.HandleFunc("GET /api/v1/videos/{id}", manage)
	mux.HandleFunc("GET /api/v1/users/{id}/videos", manage)
	mux.HandleFunc("PATCH /api/v1/videos/{id}/visibility", manage)
	mux.HandleFunc("DELETE /api/v1/videos/{id}", manage)
	mux.HandleFunc("/api/v1/uploads/{id}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Allow", "GET, HEAD")
		apperror.Write(w, 405)
	})
	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"status":"ok"}`)
	})
	mux.HandleFunc("GET /api/v1/ready", func(w http.ResponseWriter, r *http.Request) {
		policy, ok := supabase.ReadPolicy(r.Context(), cfg)
		if !ok {
			apperror.Write(w, 503)
			return
		}
		_ = json.NewEncoder(w).Encode(struct {
			Status string          `json:"status"`
			Policy supabase.Policy `json:"runtime_policy"`
		}{"ready", policy})
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/auth/register", "/api/v1/auth/login", "/api/v1/auth/challenge", "/api/v1/auth/google",
			"/api/v1/auth/refresh", "/api/v1/auth/logout", "/api/v1/videos/upload":
			w.Header().Set("Allow", "POST")
			apperror.Write(w, 405)
			return
		}
		if r.URL.Path == "/api/v1/health" || r.URL.Path == "/api/v1/ready" {
			w.Header().Set("Allow", "GET, HEAD")
			apperror.Write(w, 405)
			return
		}
		apperror.Write(w, 404)
	})
	h := limiter.Public(mux)
	return &http.Server{
		Addr:              cfg.Addr,
		MaxHeaderBytes:    middleware.MaxHeaderBytes,
		ReadHeaderTimeout: 10 * time.Second,
		ErrorLog:          log.New(io.Discard, "", 0),
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			h.ServeHTTP(w, r)
			if r.Pattern == "GET /api/v1/ready" || r.Pattern == "GET /api/v1/health" {
				observe(r.Pattern, time.Since(start))
			}
		}),
	}
}
