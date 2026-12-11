package model

import (
	"errors"
	"unicode/utf8"
)

// Userの構造体の定義
type User struct {
	Id   string `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

// バリデーションメゾットの定義
func (u User) Validate() error {
	if utf8.RuneCountInString(u.Name) == 0 || utf8.RuneCountInString(u.Name) > 50 {
		return errors.New("invalid name")
	}
	if u.Age < 20 || u.Age > 80 {
		return errors.New("invalid age")
	}
	return nil
}
