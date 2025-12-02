package main

import (
	"fmt"
	"math"
	"net/http"
	"runtime"
	"strconv"
	"strings"
)

func main() {
	fmt.Printf("Week 08 課題") // 追加
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.Handle("/", http.FileServer(http.Dir("public/")))
	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/enq", enqhandler)
	http.HandleFunc("/fdump", fdump)
	http.HandleFunc("/cal00", cal00handler)
	http.HandleFunc("/cal01", calpmhandler)
	http.HandleFunc("/sum", sumhandler)
	http.HandleFunc("/bmi", bmihandler)
	http.HandleFunc("/ca102", cal02handler)
	http.HandleFunc("/distribution", distrihandler) // 追加

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

func fdump(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	// フォームはマップとして利用でき以下で内容を確認できる．
	for k, v := range r.Form {
		fmt.Printf("%v : %v\n", k, v)
	}
}

func enqhandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	// r.FormValue("name")として，フォーム中name欄の値を得る
	fmt.Fprintln(w, r.FormValue("name")+"さん，ご協力ありがとうございます.\n年齢は"+r.FormValue("age")+"で，性別は"+r.FormValue("gend")+"で，出身地は"+r.FormValue("birthplace")+"ですね")
}

func cal00handler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	price, _ := strconv.Atoi(r.FormValue("price"))
	num, _ := strconv.Atoi(r.FormValue("num"))
	fmt.Fprint(w, "合計金額は ")
	fmt.Fprintln(w, price*num)
}

func calpmhandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	x, _ := strconv.Atoi(r.FormValue("x"))
	y, _ := strconv.Atoi(r.FormValue("y"))
	switch r.FormValue("cal0") {
	case "+":
		fmt.Fprintln(w, x+y)
	case "-":
		fmt.Fprintln(w, x-y)
	}
}

func sumhandler(w http.ResponseWriter, r *http.Request) {
	var sum, tt int
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	tokuten := strings.Split(r.FormValue("dd"), ",")
	fmt.Println(tokuten)
	for i := range tokuten {
		tt, _ = strconv.Atoi(tokuten[i])
		sum += tt
	}
	fmt.Fprintln(w, sum)
	fmt.Println(sum)
}

func bmihandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}

	we, _ := strconv.ParseFloat(r.FormValue("weight"), 64)
	he, _ := strconv.ParseFloat(r.FormValue("height"), 64)
	bmi := we / math.Pow(he/100, 2)

	// テキストデータ（utf-8）宣言
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	fmt.Fprintf(w, "BMIは %.2f です", bmi)
}

func cal02handler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	x, _ := strconv.Atoi(r.FormValue("x2"))
	y, _ := strconv.Atoi(r.FormValue("y2"))
	switch r.FormValue("ca02") {
	case "+":
		fmt.Fprintln(w, x+y)
	case "-":
		fmt.Fprintln(w, x-y)
	case "*":
		fmt.Fprintln(w, x*y)
	case "/":
		fmt.Fprintln(w, x/y)
	}
}

// 追加
func distrihandler(w http.ResponseWriter, r *http.Request) {
	var sum, tt int
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}

	// 入力値の収納
	tokuten := strings.Split(r.FormValue("dd2"), ",")

	// 点数分布の作成・sum計算
	var score [10]int = [10]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	for i := range tokuten {
		tt, _ = strconv.Atoi(tokuten[i])
		sum += tt
		switch {
		case tt >= 90:
			score[0]++
		case tt >= 80:
			score[1]++
		case tt >= 70:
			score[2]++
		case tt >= 60:
			score[3]++
		case tt >= 50:
			score[4]++
		case tt >= 40:
			score[5]++
		case tt >= 30:
			score[6]++
		case tt >= 20:
			score[7]++
		case tt >= 10:
			score[8]++
		case tt >= 0:
			score[9]++
		}
	}

	// 出力
	ave := float64(sum) / float64(len(tokuten))
	fmt.Fprintln(w, "平均点は、", ave, "です。")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "点数分布は下記のとおりです。")
	var i int
	for i = 0; i < len(score); i++ {
		fmt.Fprintln(w, 90-i*10, "点以上は，", score[i], "人です.")
	}
}
