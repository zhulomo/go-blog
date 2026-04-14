package dto

type CreateArticle struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Content     string `json:"content"`
	Status      string `json:"status"`
	CoverImage  string `json:"cover_image"`
}

type UpdateArticle struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Content     string `json:"content"`
	Status      string `json:"status"`
	CoverImage  string `json:"cover_image"`
}
