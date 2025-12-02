package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

func main() {
	// Week 03: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください
	fmt.Println("Week 03 課題")
	// 以下に実装してください
	http.HandleFunc("/webfortune", fortunehandler)
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}
func fortunehandler(w http.ResponseWriter, r *http.Request) {
	fortune := []string{"大吉", "中吉", "吉", "凶"}
	seed := time.Now().UnixNano()
	d := rand.New(rand.NewSource(seed))
	fmt.Fprintln(w, fortune[d.Int31n(4)])
}
