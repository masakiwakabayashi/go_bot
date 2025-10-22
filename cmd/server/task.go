package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	threadsAPIVersion = "v19.0"
	threadsBaseURL    = "https://graph.facebook.com"
	postTimeout       = 10 * time.Second
)

// 実際に実行したい処理
func doTask() {
	now := time.Now()
	message := buildThreadsMessage(now)
	ctx, cancel := context.WithTimeout(context.Background(), postTimeout)
	defer cancel()

	if err := postToThreads(ctx, message); err != nil {
		log.Printf("Threadsへの投稿に失敗しました: %v", err)
		return
	}

	log.Printf("Threadsに投稿しました: %s", message)
}

func buildThreadsMessage(now time.Time) string {
	if template := strings.TrimSpace(os.Getenv("THREADS_MESSAGE_TEMPLATE")); template != "" {
		return strings.ReplaceAll(template, "{time}", now.Format("2006-01-02 15:04:05"))
	}

	return fmt.Sprintf("定期タスクを実行しました: %s", now.Format("2006-01-02 15:04:05"))
}

func postToThreads(ctx context.Context, message string) error {
	userID := strings.TrimSpace(os.Getenv("THREADS_USER_ID"))
	if userID == "" {
		return fmt.Errorf("環境変数THREADS_USER_IDが設定されていません")
	}

	accessToken := strings.TrimSpace(os.Getenv("THREADS_ACCESS_TOKEN"))
	if accessToken == "" {
		return fmt.Errorf("環境変数THREADS_ACCESS_TOKENが設定されていません")
	}

	endpoint := fmt.Sprintf("%s/%s/%s/threads", threadsBaseURL, threadsAPIVersion, userID)
	form := url.Values{}
	form.Set("text", message)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("Threadsリクエストの生成に失敗しました: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("Threads投稿の送信に失敗しました: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("Threads投稿エラー: status=%d body=%s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	return nil
}
