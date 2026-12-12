package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/golangkorea/social/internal/site"
)

func main() {
	configPath := flag.String("config", "data/site.json", "path to site JSON configuration")
	outDir := flag.String("out", "dist", "output directory for static build")
	serveAddr := flag.String("serve", "", "listen address for local HTTP preview server (e.g. :8080)")
	baseURL := flag.String("base-url", "", "optional override for site base_url")
	flag.Parse()

	cfg, err := site.LoadFile(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	cfg.BaseURL = cmp.Or(*baseURL, cfg.BaseURL)

	if *serveAddr != "" {
		if err := serve(*serveAddr, *configPath, *baseURL); err != nil {
			log.Fatalf("serve: %v", err)
		}
		return
	}

	if err := site.Build(cfg, *outDir); err != nil {
		log.Fatalf("build site: %v", err)
	}

	fmt.Printf("Built %s (%d links across %d sections) -> %s/\n",
		cfg.Profile.Name, len(cfg.AllLinks()), len(cfg.Sections), *outDir)
}

func serve(addr, configPath, baseURLOverride string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg, err := site.LoadFile(configPath)
		if err != nil {
			http.Error(w, fmt.Sprintf("reload config: %v", err), http.StatusInternalServerError)
			return
		}
		cfg.BaseURL = cmp.Or(baseURLOverride, cfg.BaseURL)
		h, err := site.NewHandler(cfg)
		if err != nil {
			http.Error(w, fmt.Sprintf("render site: %v", err), http.StatusInternalServerError)
			return
		}
		h.ServeHTTP(w, r)
	})

	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	shutdownErrCh := make(chan error, 1)
	stopShutdown := context.AfterFunc(ctx, func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		shutdownErrCh <- srv.Shutdown(shutdownCtx)
	})
	defer stopShutdown()

	log.Printf("Preview server listening on http://localhost%s (config: %s)", addr, configPath)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	if ctx.Err() != nil {
		return <-shutdownErrCh
	}
	return nil
}
