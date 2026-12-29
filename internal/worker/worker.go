package worker

import (
	"context"
	"log"
	"time"

	"github.com/zhannurr-png/assignment2/internal/model"
)

func Start(ctx context.Context, interval time.Duration, stats func() model.Stats) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				st := stats()
				log.Printf("stats: requests=%d keys=%d", st.Requests, st.Keys)
			case <-ctx.Done():
				log.Println("worker stopped")
				return
			}
		}
	}()
	return done
}
