package dto

type CreateComment struct {
	Content  string `json:"content" binding:"required"`
	ParentID *uint  `json:"parent_id"`
}

type CommentResponse struct {
	ID        uint              `json:"id"`
	Content   string            `json:"content"`
	ArticleID uint              `json:"article_id"`
	UserID    uint              `json:"user_id"`
	ParentID  *uint             `json:"parent_id"`
	CreatedAt string            `json:"created_at"`
	Replies   []CommentResponse `json:"replies,omitempty"`
}
