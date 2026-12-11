package controller

import (
	"encoding/json"
	"log"
	"net/http"

	"db/usecase"
)

func SearchUserHandler(w http.ResponseWriter, r *http.Request) {
	// ②-1
	name := r.URL.Query().Get("name")
	if name == "" {
		log.Println("fail: name is empty")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	users, err := usecase.SearchUsers(name)
	if err != nil {
		//errlogの出力はdaoで実行
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// ②-4
	bytes, err := json.Marshal(users)
	if err != nil {
		log.Printf("fail: json.Marshal, %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(bytes)
}
