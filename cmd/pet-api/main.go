package main

// Setup based on: https://grafana.com/blog/2024/02/09/how-i-write-http-services-in-go-after-13-years/

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"time"

	petrepository "github.com/danielpodwysocki/go-projecttemplate/internal/repositories/PetRepository"
)

func main() {
	ctx := context.Background()
	if err := run(ctx, os.Stdout, os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, w io.Writer, args []string) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt)
	defer stop()

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	dogRepo := petrepository.MockDogRepository{}
	catRepo := petrepository.MockCatRepository{}

	srv := NewServer(dogRepo, catRepo)

	httpServer := &http.Server{
		Addr:    net.JoinHostPort("", port),
		Handler: srv,
	}

	go func() {
		fmt.Fprintf(w, "listening on %s\n", httpServer.Addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "error listening: %s\n", err)
		}
	}()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			fmt.Fprintf(os.Stderr, "error shutting down: %s\n", err)
		}
	}()

	wg.Wait()
	return nil
}
