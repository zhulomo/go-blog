package repository

import (
	"time"

	"github.com/zhulomo/go-blog/config"
)

type Article struct {
	ID          uint      `gorm:"primaryKey"`
	Title       string    `gorm:"type:varchar(255);not null"`
	Description string    `gorm:"type:varchar(500)"`
	Content     string    `gorm:"type:text;not null"`
	Status      string    `gorm:"type:varchar(20);default:'draft'"`
	CoverImage  string    `gorm:"type:varchar(255)"`
	UserID      uint      `gorm:"not null;index"`
	User        User      `gorm:"foreignKey:UserID"`
	Comments    []Comment `gorm:"foreignKey:ArticleID"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func CreateArticle(article *Article) error {
	result := config.DB.Create(article)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func GetArticleByID(id uint) (*Article, error) {
	var article Article
	err := config.DB.Where("ID = ?", id).First(&article).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

func UpdateArticle(article *Article) error {
	err := config.DB.Save(article).Error
	if err != nil {
		return err
	}
	return nil
}

func DeleteArticle(id uint) error {
	err := config.DB.Where("ID = ?", id).Delete(&Article{}).Error

	if err != nil {
		return err
	}

	return nil
}
