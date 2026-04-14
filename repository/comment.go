package repository

import "time"

type Comment struct {
	ID        uint      `gorm:"primaryKey"`
	Content   string    `gorm:"type:varchar(255);not null"`
	ArticleID uint      `gorm:"not null;index"`
	UserID    uint      `gorm:"not null;index"`
	ParentID  *uint     `gorm:"index"` // 允许为空（顶级评论）
	Replies   []Comment `gorm:"foreignKey:ParentID"`
	CreatedAt time.Time
}
