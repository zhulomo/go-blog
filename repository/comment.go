package repository

import (
	"time"

	"github.com/zhulomo/go-blog/config"
)

type Comment struct {
	ID        uint      `gorm:"primaryKey"`
	Content   string    `gorm:"type:varchar(255);not null"`
	ArticleID uint      `gorm:"not null;index"`
	UserID    uint      `gorm:"not null;index"`
	ParentID  *uint     `gorm:"index"` // 允许为空（顶级评论）
	Replies   []Comment `gorm:"foreignKey:ParentID;constraint:OnDelete:CASCADE"`
	CreatedAt time.Time
}

// CreateComment 保存新评论。
func CreateComment(comment *Comment) error {
	return config.DB.Create(comment).Error
}

// GetCommentByID 根据 ID 查询评论。
func GetCommentByID(id uint) (*Comment, error) {
	var comment Comment
	err := config.DB.Where("id = ?", id).First(&comment).Error
	if err != nil {
		return nil, err
	}
	return &comment, nil
}

// ListCommentsByArticleID 查询文章的顶级评论，并预加载一层回复。
func ListCommentsByArticleID(articleID uint) ([]Comment, error) {
	var comments []Comment
	err := config.DB.
		Where("article_id = ? AND parent_id IS NULL", articleID).
		Preload("Replies").
		Order("created_at ASC").
		Find(&comments).Error
	if err != nil {
		return nil, err
	}
	return comments, nil
}

// DeleteComment 根据 ID 删除评论。
func DeleteComment(id uint) error {
	return config.DB.Where("id = ?", id).Delete(&Comment{}).Error
}
