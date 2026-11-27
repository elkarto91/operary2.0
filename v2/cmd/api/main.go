package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/elkarto91/operary2.0/v2/internal/server"
	"github.com/elkarto91/operary2.0/v2/internal/identity"
	"github.com/elkarto91/operary2.0/v2/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if err := run(logger); err != nil {
		logger.Error("service.stopped", "error_code", "STARTUP_OR_RUNTIME_FAILURE", "error", err.Error())
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	addr := os.Getenv("OPERARY_LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8082"
	}
	// Binding publicly is an explicit deployment decision. Never silently expose the bootstrap API.
	host, _, err := net.SplitHostPort(addr)
	if err != nil || (host != "127.0.0.1" && host != "localhost" && host != "::1") {
		return errors.New("OPERARY_LISTEN_ADDR must be a valid loopback host:port until auth and deployment review")
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	var verifier *identity.Verifier
	var database *store.Store
	key,issuer,audience,dsn:=os.Getenv("OPERARY_OIDC_PUBLIC_KEY_PEM"),os.Getenv("OPERARY_OIDC_ISSUER"),os.Getenv("OPERARY_OIDC_AUDIENCE"),os.Getenv("DATABASE_URL")
	if key!="" || issuer!="" || audience!="" || dsn!="" {
		if key=="" || issuer=="" || audience=="" || dsn=="" {return errors.New("incomplete database/OIDC configuration; refusing to start")}
		verifier,err=identity.NewVerifier(key,issuer,audience)
		if err!=nil{return err}
		database,err=store.Open(dsn)
		if err!=nil{return err}
		defer database.Close()
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           server.NewHandlerWithDependencies(logger,verifier,database),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	errCh := make(chan error, 1)
	go func() {
		logger.Info("service.starting", "address", addr, "release", "v2-foundation-pr01")
		errCh <- srv.ListenAndServe()
	}()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
