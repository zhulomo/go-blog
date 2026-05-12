package service

import (
	"strings"
	"time"

	"github.com/zhulomo/go-blog/dto"
	"github.com/zhulomo/go-blog/repository"
)

const defaultPageSize = 10

// articleToResponse 将数据库模型转换为接口返回结构。
func articleToResponse(article repository.Article) dto.ArticleResponse {
	return dto.ArticleResponse{
		ID:          article.ID,
		Title:       article.Title,
		Description: article.Description,
		Content:     article.Content,
		Status:      article.Status,
		CoverImage:  article.CoverImage,
		UserID:      article.UserID,
		Username:    article.User.Username,
		CreatedAt:   article.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   article.UpdatedAt.Format(time.RFC3339),
	}
}

// normalizeStatus 统一文章状态的默认值。
func normalizeStatus(status string) string {
	status = strings.TrimSpace(status)
	if status == "" {
		return "draft"
	}
	return status
}

// canManageArticle 判断当前用户是否能修改或删除文章。
func canManageArticle(article *repository.Article, userID uint, role string) bool {
	return role == "admin" || article.UserID == userID
}

// ListArticles 查询文章列表，并处理分页边界。
func ListArticles(page, pageSize int, keyword, status string) (dto.ArticleListResponse, error) {
	// 避免非法分页参数传到数据库层。
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = defaultPageSize
	}
	if pageSize > 100 {
		pageSize = 100
	}

	articles, total, err := repository.ListArticles(page, pageSize, keyword, status)
	if err != nil {
		return dto.ArticleListResponse{}, dto.AppError{Code: 500, Msg: "list articles failed", Err: err}
	}

	// 统一通过 response DTO 返回，避免直接暴露数据库模型。
	list := make([]dto.ArticleResponse, 0, len(articles))
	for _, article := range articles {
		list = append(list, articleToResponse(article))
	}

	return dto.ArticleListResponse{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// GetArticle 查询单篇文章详情。
func GetArticle(id uint) (dto.ArticleResponse, error) {
	article, err := repository.GetArticleByID(id)
	if err != nil {
		return dto.ArticleResponse{}, dto.AppError{Code: 404, Msg: "article not found", Err: err}
	}
	return articleToResponse(*article), nil
}

// CreateArticle 创建文章并返回创建后的数据。
func CreateArticle(id uint, req dto.CreateArticle) (dto.ArticleResponse, error) {
	article := repository.Article{
		Title:       req.Title,
		Description: req.Description,
		Content:     req.Content,
		Status:      normalizeStatus(req.Status),
		UserID:      id,
		CoverImage:  req.CoverImage,
		CreatedAt:   time.Now(),
	}
	if err := repository.CreateArticle(&article); err != nil {
		return dto.ArticleResponse{}, dto.AppError{Code: 500, Msg: "create article failed", Err: err}
	}
	return articleToResponse(article), nil
}

// UpdateArticle 更新文章，只有作者本人或 admin 可以操作。
func UpdateArticle(id, userID uint, role string, req dto.UpdateArticle) (dto.ArticleResponse, error) {
	article, err := repository.GetArticleByID(id)
	if err != nil {
		return dto.ArticleResponse{}, dto.AppError{Code: 404, Msg: "article not found", Err: err}

	}
	if !canManageArticle(article, userID, role) {
		return dto.ArticleResponse{}, dto.AppError{Code: 403, Msg: "permission denied"}
	}
	article.Title = req.Title
	article.Description = req.Description
	article.Content = req.Content
	article.Status = normalizeStatus(req.Status)
	article.CoverImage = req.CoverImage
	article.UpdatedAt = time.Now()
	if err := repository.UpdateArticle(article); err != nil {
		return dto.ArticleResponse{}, dto.AppError{Code: 500, Msg: "update failed", Err: err}
	}
	return articleToResponse(*article), nil
}

// DeleteArticle 删除文章，只有作者本人或 admin 可以操作。
func DeleteArticle(id, userID uint, role string) error {
	article, err := repository.GetArticleByID(id)
	if err != nil {
		return dto.AppError{Code: 404, Msg: "article not found", Err: err}
	}
	if !canManageArticle(article, userID, role) {
		return dto.AppError{Code: 403, Msg: "permission denied"}
	}
	if err := repository.DeleteArticle(id); err != nil {
		return dto.AppError{Code: 500, Msg: "delete failed", Err: err}
	}
	return nil
}
