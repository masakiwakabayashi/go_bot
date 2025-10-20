package main

import (
	"fmt"
	"time"
)

func main() {
	// 別のゴルーチンで定期実行処理を開始
	go startHourlyTask()

	// メイン関数が終了しないようにブロック（本番では他の処理を行うなど）
	select {}
}

// 1時間ごとに実行される関数
func startHourlyTask() {
	ticker := time.NewTicker(1 * time.Hour) // 1時間間隔で実行
	defer ticker.Stop()

	for {
		// 最初の1回をすぐに実行したい場合はここで呼ぶ
		doTask()

		// 次のタイミングまで待機
		<-ticker.C
	}
}

// 実際に実行したい処理
func doTask() {
	fmt.Println("タスクを実行しました:", time.Now().Format("2006-01-02 15:04:05"))
	// ここに実際の処理を記述
}
