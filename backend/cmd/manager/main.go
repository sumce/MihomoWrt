package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sumce/MihomoWrt/backend/internal/adapters/checkpoint"
	"github.com/sumce/MihomoWrt/backend/internal/adapters/mihomo"
	"github.com/sumce/MihomoWrt/backend/internal/adapters/openwrt"
	"github.com/sumce/MihomoWrt/backend/internal/adapters/samples"
	"github.com/sumce/MihomoWrt/backend/internal/application"
	httpapi "github.com/sumce/MihomoWrt/backend/internal/transport/http"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	if err := run(); err != nil {
		slog.Error("manager stopped", "reason", err.Error())
		os.Exit(1)
	}
}
func run() error {
	port := flag.Uint("port", 8787, "local TCP port (0 for an ephemeral port)")
	fixtures := flag.String("fixtures", "tests/fixtures", "synthetic fixture directory")
	assets := flag.String("web", "web/dist", "built UI directory")
	file := flag.String("state", ".run/demo.json", "private demo checkpoint")
	flag.Parse()
	catalog := samples.Catalog{FS: os.DirFS(*fixtures)}
	store := checkpoint.File(*file)
	state, err := store.Load()
	if errors.Is(err, os.ErrNotExist) {
		state, err = catalog.Initial()
	}
	if err != nil {
		return errors.New("cannot read fixtures or checkpoint")
	}
	manager, err := application.New(state, &mihomo.Simulator{}, &openwrt.Simulator{}, store)
	if err != nil {
		return errors.New("initial state rejected")
	}
	l, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		return errors.New("loopback port unavailable")
	}
	srv := http.Server{Handler: httpapi.New(manager, catalog, os.DirFS(*assets)), ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 8 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10, ErrorLog: log.New(io.Discard, "", 0)}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() { done <- srv.Serve(l) }()
	slog.Info("simulation ready", "url", "http://"+l.Addr().String())
	select {
	case <-ctx.Done():
		timeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(timeout)
	case <-done:
		return errors.New("HTTP server stopped")
	}
}
