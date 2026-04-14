package service

import (
	"time"

	"github.com/zhulomo/go-blog/dto"
	"github.com/zhulomo/go-blog/repository"
)

func CreateArticle(id uint, req dto.CreateArticle) error {
	article := repository.Article{
		Title:       req.Title,
		Description: req.Description,
		Content:     req.Content,
		Status:      req.Status,
		UserID:      id,
		CoverImage:  req.CoverImage,
		CreatedAt:   time.Now(),
	}
	if err := repository.CreateArticle(&article); err != nil {
		return dto.AppError{Code: 500, Msg: "create article failed"}
	}
	return nil
}

func UpdateArticle(id uint, req dto.UpdateArticle) error {
	article, err := repository.GetArticleByID(id)
	if err != nil {
		return dto.AppError{Code: 404, Msg: "article not found", Err: err}

	}
	article.Title = req.Title
	article.Description = req.Description
	article.Content = req.Content
	article.Status = req.Status
	article.CoverImage = req.CoverImage
	article.UpdatedAt = time.Now()
	if err := repository.UpdateArticle(article); err != nil {
		return dto.AppError{Code: 500, Msg: "update failed", Err: err}
	}
	return nil
}

func DeleteArticle(id uint) error {
	if err := repository.DeleteArticle(id); err != nil {
		return dto.AppError{Code: 500, Msg: "delete failed", Err: err}
	}
	return nil
}
