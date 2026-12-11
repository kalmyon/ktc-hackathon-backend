package main

import (
	"log"
	"net/http"

	"db/controller"
	"db/dao"

	"os"
)

func handler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		controller.SearchUserHandler(w, r) //w,rをそのまま渡す
	case http.MethodPost:
		controller.RegisterUserHandler(w, r)
	default:
		log.Printf("fail: HTTP Method is %s\n", r.Method)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
}

func main() {
	http.HandleFunc("/user", handler)

	// ③ Ctrl+CでHTTPサーバー停止時にDBをクローズする
	dao.CloseDBWithSysCall()

	port:= os.Getenv("PORT")
	if port == "" {
		port = "8080" // デフォルトのポート番号
	}
	// 環境変数で与えられたポートでリクエストを待ち受ける
	log.Println("Listening...")
	if err := http.ListenAndServe(":" + port, nil); err != nil {
		log.Fatal(err)
	}
}
