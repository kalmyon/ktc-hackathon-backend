package usecase

import (
	"db/dao"
	"db/model"
)

func SearchUsers(name string) ([]model.User, error) {
	return dao.SearchUsersByName(name)
}