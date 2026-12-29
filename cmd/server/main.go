// Command server runs Unsettled Settlers: the HTTP API, WebSocket game rooms,
// embedded web app and optional PostgreSQL persistence.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/kalebsmith/unsettled-settlers/internal/httpapi"
	"github.com/kalebsmith/unsettled-settlers/internal/room"
	"github.com/kalebsmith/unsettled-settlers/internal/store"
	"github.com/kalebsmith/unsettled-settlers/web"
)

type config struct {
	Addr         string
	DatabaseURL  string
	PublicURL    string
	CookieSecure bool
	LogLevel     slog.Level
	// Container is true when running under Compose; interface addresses inside
	// a container are not reachable from other LAN devices, so the banner
	// shows the published host port and a LAN-IP hint instead.
	Container bool
	HostPort  string
}

func loadConfig() config {
	return config{
		Addr:         envOr("ADDR", ":8080"),
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		PublicURL:    strings.TrimRight(os.Getenv("PUBLIC_URL"), "/"),
		CookieSecure: envBool("COOKIE_SECURE", false),
		LogLevel:     parseLevel(envOr("LOG_LEVEL", "info")),
		Container:    envBool("CONTAINER", false),
		HostPort:     envOr("HOST_PORT", "8080"),
	}
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: loadConfig().LogLevel}))
	slog.SetDefault(logger)
	if err := run(logger); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg := loadConfig()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var st store.Store
	var pg *store.Postgres
	if cfg.DatabaseURL != "" {
		openCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		var err error
		pg, err = store.OpenPostgres(openCtx, cfg.DatabaseURL)
		if err != nil {
			return fmt.Errorf("postgres: %w", err)
		}
		defer pg.Close()
		st = pg
		logger.Info("using postgres store")
	} else {
		st = store.NewMemory()
		logger.Warn("DATABASE_URL is empty: using in-memory storage; active games will not survive a server restart")
	}

	hub := room.NewHub(st, logger)
	api := httpapi.New(hub, st, httpapi.Config{
		PublicURL: cfg.PublicURL, CookieSecure: cfg.CookieSecure,
	}, web.Dist(), logger)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
	}

	ln, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", cfg.Addr, err)
	}
	logger.Info("server listening", "addr", ln.Addr().String(), "urls", startupURLs(cfg, ln.Addr()))
	printBanner(cfg, ln.Addr())

	var wg sync.WaitGroup
	// Periodic cleanup of expired sessions, lobbies and finished games.
	wg.Go(func() {
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				if err := hub.CleanupExpired(cleanupCtx); err != nil {
					logger.Warn("cleanup expired records", "error", err)
				}
				cancel()
			}
		}
	})

	serveErr := make(chan error, 1)
	go func() {
		logger.Info("http server started", "addr", ln.Addr().String())
		serveErr <- srv.Serve(ln)
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutdown requested")
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			hub.Close()
			return fmt.Errorf("serve: %w", err)
		}
	}

	hub.Close()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Warn("graceful shutdown failed", "error", err)
		_ = srv.Close()
	}
	wg.Wait()
	logger.Info("server stopped cleanly")
	return nil
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return parsed
}

func parseLevel(raw string) slog.Level {
	switch strings.ToLower(raw) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func startupURLs(cfg config, addr net.Addr) []string {
	if cfg.PublicURL != "" {
		return []string{cfg.PublicURL}
	}
	if cfg.Container {
		return []string{"http://localhost:" + cfg.HostPort}
	}
	var port string
	if tcp, ok := addr.(*net.TCPAddr); ok {
		port = strconv.Itoa(tcp.Port)
	} else {
		port = httpapi.ListenPort(cfg.Addr)
	}
	urls := []string{"http://localhost:" + port}
	host, _, err := net.SplitHostPort(cfg.Addr)
	if err == nil && host != "" && host != "0.0.0.0" && host != "::" && host != "localhost" {
		urls = []string{"http://" + net.JoinHostPort(host, port)}
		return urls
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return urls
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipNet.IP.To4()
			if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() {
				continue
			}
			urls = append(urls, "http://"+net.JoinHostPort(ip4.String(), port))
		}
	}
	return urls
}

func printBanner(cfg config, addr net.Addr) {
	urls := startupURLs(cfg, addr)
	var b strings.Builder
	b.WriteString("\n  Unsettled Settlers is ready\n")
	if cfg.Container {
		b.WriteString("    On this computer:  http://localhost:")
		b.WriteString(cfg.HostPort)
		b.WriteString("\n")
		b.WriteString("    From other devices: http://<this-computer's-LAN-IP>:")
		b.WriteString(cfg.HostPort)
		b.WriteString("\n")
		b.WriteString("    (The container's own interface addresses aren't reachable from other devices.)\n")
		b.WriteString("    To invite friends, open the LAN-IP address above in your browser, then copy the invite link.\n\n")
	} else {
		for _, u := range urls {
			b.WriteString("    ")
			b.WriteString(u)
			b.WriteString("\n")
		}
		b.WriteString("  Share the LAN address above; invite links use whatever address you opened.\n\n")
	}
	_, _ = os.Stdout.WriteString(b.String())
}
