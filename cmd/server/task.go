package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const (
	blueskySessionEndpoint     = "https://bsky.social/xrpc/com.atproto.server.createSession"
	blueskyCreateRecordEndpoint = "https://bsky.social/xrpc/com.atproto.repo.createRecord"
)

// 実際に実行したい処理
func doTask() {
	if err := postToBluesky("こんにちは"); err != nil {
		log.Printf("failed scheduled Bluesky post: %v", err)
		return
	}

	log.Println("posted 'こんにちは' to Bluesky")
}

func postToBluesky(text string) error {
	identifier := os.Getenv("BLUESKY_IDENTIFIER")
	password := os.Getenv("BLUESKY_PASSWORD")
	if identifier == "" || password == "" {
		return fmt.Errorf("Bluesky credentials not provided")
	}

	client := &http.Client{Timeout: 10 * time.Second}
	accessToken, did, err := blueskyLogin(client, identifier, password)
	if err != nil {
		return fmt.Errorf("authenticate with Bluesky: %w", err)
	}

	if err := blueskyCreatePost(client, did, accessToken, text); err != nil {
		return fmt.Errorf("post to Bluesky: %w", err)
	}

	return nil
}

func blueskyLogin(client *http.Client, identifier, password string) (string, string, error) {
	body := map[string]string{
		"identifier": identifier,
		"password":  password,
	}
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(body); err != nil {
		return "", "", fmt.Errorf("encode session request: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, blueskySessionEndpoint, &buf)
	if err != nil {
		return "", "", fmt.Errorf("build session request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("execute session request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(resp.Body)
		return "", "", fmt.Errorf("session request failed: status=%d body=%s", resp.StatusCode, data)
	}

	var sessionResp struct {
		AccessJwt string `json:"accessJwt"`
		Did       string `json:"did"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&sessionResp); err != nil {
		return "", "", fmt.Errorf("decode session response: %w", err)
	}
	if sessionResp.AccessJwt == "" || sessionResp.Did == "" {
		return "", "", fmt.Errorf("session response missing required fields")
	}

	return sessionResp.AccessJwt, sessionResp.Did, nil
}

func blueskyCreatePost(client *http.Client, repo, accessToken, text string) error {
	record := map[string]interface{}{
		"$type":     "app.bsky.feed.post",
		"text":      text,
		"createdAt": time.Now().UTC().Format(time.RFC3339Nano),
		"langs":     []string{"ja"},
	}
	body := map[string]interface{}{
		"repo":       repo,
		"collection": "app.bsky.feed.post",
		"record":     record,
	}
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(body); err != nil {
		return fmt.Errorf("encode create record request: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, blueskyCreateRecordEndpoint, &buf)
	if err != nil {
		return fmt.Errorf("build create record request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("execute create record request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode/100 != 2 {
		data, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("create record request failed: status=%d body=%s", resp.StatusCode, data)
	}

	return nil
}
