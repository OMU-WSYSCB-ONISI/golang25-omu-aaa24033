package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	// Week 04: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください
	fmt.Println("Week 04 課題")

	// 以下に実装してください
	http.HandleFunc("/info", info)
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func info(w http.ResponseWriter, r *http.Request) {
	jst, _ := time.LoadLocation("Asia/Tokyo")
	var h map[string][]string = r.Header

	// 出力
	fmt.Fprint(w, "今の時刻は")
	fmt.Fprint(w, (time.Now().In(jst)).Format("15:04"))
	fmt.Fprint(w, "で，利用しているブラウザは")
	fmt.Fprint(w, h["User-Agent"][0])
	fmt.Fprint(w, "ですね")
}
