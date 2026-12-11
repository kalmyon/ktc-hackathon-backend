package controller

import (
	"encoding/json"
	"log"
	"net/http"

	"db/model"
	"db/usecase"
)

// httpの都合でできた型なのでmodelではなくここに記述
type UserResForHTTPPost struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func RegisterUserHandler(w http.ResponseWriter, r *http.Request) {
	var u UserResForHTTPPost
	err := json.NewDecoder(r.Body).Decode(&u)
	if err != nil {
		log.Printf("fail: json.NewDecoder, %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	//バリデーションはmodelのUser構造体のValidateメソッドで
	user := model.User{Name: u.Name, Age: u.Age}
	if err := user.Validate(); err != nil {
		log.Printf("fail: User is invalid, %v\n", u)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	id, err := usecase.RegisterUser(u.Name, u.Age) //idの生成はusecaseで
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	idRes := map[string]string{"id": id}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(idRes)
}
