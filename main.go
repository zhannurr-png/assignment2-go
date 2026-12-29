package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/zhannurr-png/assignment2/internal/server"
	"github.com/zhannurr-png/assignment2/internal/store"
	"github.com/zhannurr-png/assignment2/internal/worker"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	st := store.NewStore[string, string]()
	app := server.NewServer(st)
	workerDone := worker.Start(ctx, 5*time.Second, app.Stats)

	httpServer := &http.Server{Addr: ":8080", Handler: app.Routes()}
	go func() {
		log.Println("listening on :8080")
		if err := httpServer.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("server error: ", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Println("shutdown error:", err)
	}

	<-workerDone
	log.Println("server stopped")
}
