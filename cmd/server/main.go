package main

import "time"

func main() {
	go startHourlyTask()
	startHTTPServer()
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
