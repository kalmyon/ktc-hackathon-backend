package usecase

import (
	"db/dao"
	"db/model"

	"github.com/oklog/ulid/v2"
)

// idを生成し、DBに送る関数
func RegisterUser(name string, age int) (string, error) {
	id := ulid.Make().String()
	u := model.User{
		Id:   id,
		Name: name,
		Age:  age,
	}
	err := dao.InsertUser(u)
	if err != nil {
		return "", err
	}
	return id, nil
}
