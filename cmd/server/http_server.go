package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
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

type blueskyPostRequest struct {
	Text string `json:"text"`
}

func handleBlueskyPost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	defer r.Body.Close()

	var req blueskyPostRequest
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	req.Text = strings.TrimSpace(req.Text)
	if req.Text == "" {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "text is required"})
		return
	}

	if err := postToBluesky(req.Text); err != nil {
		log.Printf("failed to post via HTTP endpoint: %v", err)
		respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to post to Bluesky"})
		return
	}

	respondJSON(w, http.StatusCreated, map[string]string{"status": "posted"})
}

func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("failed to write JSON response: %v", err)
	}
}
