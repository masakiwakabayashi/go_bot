package main

import (
	"log"
	"net/http"
)

func startHTTPServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/bluesky/posts", handleBlueskyPost)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Println("HTTP server listening on :8080")
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
