package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"sync/atomic"

	"github.com/zhannurr-png/assignment2/internal/model"
)

const (
	baseURL     = "http://127.0.0.1:8080"
	goroutines  = 50
	perRoutine  = 20
	contentType = "application/json"
)

func main() {
	var wg sync.WaitGroup
	var sent, failed atomic.Int64

	for g := range goroutines {
		wg.Go(func() {
			for i := range perRoutine {
				pair := model.Pair{Key: fmt.Sprintf("g%d-%d", g, i), Value: "v"}
				if err := post(pair); err != nil {
					failed.Add(1)
					continue
				}
				sent.Add(1)
			}
		})
	}
	wg.Wait()
	fmt.Printf("POST /data: %d ok, %d failed\n", sent.Load(), failed.Load())

	stats, err := getStats()
	if err != nil {
		log.Fatal("get stats: ", err)
	}
	fmt.Printf("requests sent: %d (POST + 1 GET /stats)\n", sent.Load()+1)
	fmt.Printf("server reports: %d requests, %d keys\n", stats.Requests, stats.Keys)
}

func post(p model.Pair) error {
	body, err := json.Marshal(p)
	if err != nil {
		return err
	}
	resp, err := http.Post(baseURL+"/data", contentType, bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		return err
	}
	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("unexpected status %s", resp.Status)
	}
	return nil
}

func getStats() (model.Stats, error) {
	var st model.Stats
	resp, err := http.Get(baseURL + "/stats")
	if err != nil {
		return st, err
	}
	defer resp.Body.Close()
	err = json.NewDecoder(resp.Body).Decode(&st)
	return st, err
}
