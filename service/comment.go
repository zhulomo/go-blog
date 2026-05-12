package service

import (
	"time"

	"github.com/zhulomo/go-blog/dto"
	"github.com/zhulomo/go-blog/repository"
)

// commentToResponse 将评论模型转换为接口返回结构，并递归处理回复。
func commentToResponse(comment repository.Comment) dto.CommentResponse {
	replies := make([]dto.CommentResponse, 0, len(comment.Replies))
	for _, reply := range comment.Replies {
		replies = append(replies, commentToResponse(reply))
	}

	return dto.CommentResponse{
		ID:        comment.ID,
		Content:   comment.Content,
		ArticleID: comment.ArticleID,
		UserID:    comment.UserID,
		ParentID:  comment.ParentID,
		CreatedAt: comment.CreatedAt.Format(time.RFC3339),
		Replies:   replies,
	}
}

// ListComments 查询某篇文章的评论列表。
func ListComments(articleID uint) ([]dto.CommentResponse, error) {
	// 先确认文章存在，避免给不存在的文章返回空评论列表。
	if _, err := repository.GetArticleByID(articleID); err != nil {
		return nil, dto.AppError{Code: 404, Msg: "article not found", Err: err}
	}

	comments, err := repository.ListCommentsByArticleID(articleID)
	if err != nil {
		return nil, dto.AppError{Code: 500, Msg: "list comments failed", Err: err}
	}

	result := make([]dto.CommentResponse, 0, len(comments))
	for _, comment := range comments {
		result = append(result, commentToResponse(comment))
	}
	return result, nil
}

// CreateComment 创建评论；ParentID 不为空时表示回复某条评论。
func CreateComment(articleID, userID uint, req dto.CreateComment) (dto.CommentResponse, error) {
	if _, err := repository.GetArticleByID(articleID); err != nil {
		return dto.CommentResponse{}, dto.AppError{Code: 404, Msg: "article not found", Err: err}
	}

	// 回复必须挂在同一篇文章的已有评论下面。
	if req.ParentID != nil {
		parent, err := repository.GetCommentByID(*req.ParentID)
		if err != nil {
			return dto.CommentResponse{}, dto.AppError{Code: 404, Msg: "parent comment not found", Err: err}
		}
		if parent.ArticleID != articleID {
			return dto.CommentResponse{}, dto.AppError{Code: 400, Msg: "parent comment belongs to another article"}
		}
	}

	comment := repository.Comment{
		Content:   req.Content,
		ArticleID: articleID,
		UserID:    userID,
		ParentID:  req.ParentID,
		CreatedAt: time.Now(),
	}
	if err := repository.CreateComment(&comment); err != nil {
		return dto.CommentResponse{}, dto.AppError{Code: 500, Msg: "create comment failed", Err: err}
	}

	return commentToResponse(comment), nil
}

// DeleteComment 删除评论，只有本人或 admin 可以操作。
func DeleteComment(id, userID uint, role string) error {
	comment, err := repository.GetCommentByID(id)
	if err != nil {
		return dto.AppError{Code: 404, Msg: "comment not found", Err: err}
	}
	if role != "admin" && comment.UserID != userID {
		return dto.AppError{Code: 403, Msg: "permission denied"}
	}
	if err := repository.DeleteComment(id); err != nil {
		return dto.AppError{Code: 500, Msg: "delete comment failed", Err: err}
	}
	return nil
}
