package service

import (
	"github.com/zhulomo/go-blog/dto"
	"github.com/zhulomo/go-blog/repository"
	"github.com/zhulomo/go-blog/utils"
)

func Login(username, password string) (string, error) {
	if username == "" || password == "" {

		return "", dto.AppError{Code: 400, Msg: "username and password required"}
	}

	user, err := repository.GetUserByUsername(username)
	if err != nil || user == nil {

		return "", dto.AppError{Code: 404, Msg: "user does not exist", Err: err}
	}
	if err := utils.CheckPassword(password, user.Password); err != nil {

		return "", dto.AppError{Code: 401, Msg: "password incorrect", Err: err}
	}
	token, err := utils.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil {

		return "", dto.AppError{Code: 500, Msg: "failed to generate token", Err: err}
	}
	return token, nil

}
