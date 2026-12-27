package main

import (
	"log"
	"net/http"

	"github.com/zhannurr-png/assignment2/internal/server"
	"github.com/zhannurr-png/assignment2/internal/store"
)

func main() {
	store := store.NewStore[string, string]()
	server := server.NewServer(store)
	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", server.Routes()))
}
