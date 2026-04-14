package service

import (
	"github.com/zhulomo/go-blog/config"
	"github.com/zhulomo/go-blog/dto"
	"github.com/zhulomo/go-blog/repository"
	"github.com/zhulomo/go-blog/utils"
)

func Register(username, password string) (repository.User, error) {
	//校验
	if username == "" || password == "" {

		return repository.User{}, dto.AppError{Code: 400, Msg: "username and password required"}
	}

	hashedPassword, err := utils.HashPassword(password)
	if err != nil {

		return repository.User{}, dto.AppError{Code: 500, Msg: "failed to hash password", Err: err}
	}

	user := repository.User{
		Username: username,
		Password: hashedPassword,
		Role:     "user",
	}

	//检查是否存在
	if err := config.DB.Create(&user).Error; err != nil {

		return repository.User{}, dto.AppError{Code: 409, Msg: "user already exist", Err: err}

	}
	return user, nil
}
