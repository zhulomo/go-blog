package repository

import (
	"time"

	"github.com/zhulomo/go-blog/config"
	"gorm.io/gorm"
)

type Article struct {
	ID          uint      `gorm:"primaryKey"`
	Title       string    `gorm:"type:varchar(255);not null"`
	Description string    `gorm:"type:varchar(500)"`
	Content     string    `gorm:"type:text;not null"`
	Status      string    `gorm:"type:varchar(20);default:'draft'"`
	CoverImage  string    `gorm:"type:varchar(255)"`
	UserID      uint      `gorm:"not null;index"`
	User        User      `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Comments    []Comment `gorm:"foreignKey:ArticleID;constraint:OnDelete:CASCADE"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// CreateArticle 保存新文章。
func CreateArticle(article *Article) error {
	result := config.DB.Create(article)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

// ListArticles 按分页和筛选条件查询文章。
func ListArticles(page, pageSize int, keyword, status string) ([]Article, int64, error) {
	var articles []Article
	var total int64

	query := config.DB.Model(&Article{})
	// keyword 同时匹配标题和描述。
	if keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("title LIKE ? OR description LIKE ?", like, like)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.Preload("User").Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&articles).Error
	if err != nil {
		return nil, 0, err
	}

	return articles, total, nil
}

// GetArticleByID 根据 ID 查询文章。
func GetArticleByID(id uint) (*Article, error) {
	var article Article
	err := config.DB.Preload("User").Where("ID = ?", id).First(&article).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

// UpdateArticle 保存文章修改。
func UpdateArticle(article *Article) error {
	err := config.DB.Save(article).Error
	if err != nil {
		return err
	}
	return nil
}

// DeleteArticle 根据 ID 删除文章。
func DeleteArticle(id uint) error {
	return config.DB.Transaction(func(tx *gorm.DB) error {
		// 先删评论，避免已有数据库未配置级联删除时触发外键约束。
		var comments []Comment
		if err := tx.Where("article_id = ?", id).Order("id DESC").Find(&comments).Error; err != nil {
			return err
		}
		for _, comment := range comments {
			if err := tx.Delete(&comment).Error; err != nil {
				return err
			}
		}

		return tx.Where("id = ?", id).Delete(&Article{}).Error
	})
}
