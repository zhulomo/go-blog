package repository

import (
	"errors"

	"github.com/zhulomo/go-blog/config"
	"gorm.io/gorm"
)

type User struct {
	ID       uint   `gorm:"primaryKey"`
	Username string `gorm:"unique"`
	Password string
	Role     string `gorm:"default:user"`
}

func GetUserByUsername(username string) (*User, error) {
	var user User

	err := config.DB.Where("username = ?", username).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // 用户不存在
		}
		return nil, err
	}

	return &user, nil
}
