package presenter

import "github.com/thanhtt-3322/conduit/internal/models"

// Comment là một bình luận trong response.
type Comment struct {
	ID        uint    `json:"id"`
	CreatedAt string  `json:"createdAt"`
	UpdatedAt string  `json:"updatedAt"`
	Body      string  `json:"body"`
	Author    Profile `json:"author"`
}

// NewComment cần c.Author đã được nạp.
func NewComment(c models.Comment) Comment {
	return Comment{
		ID:        c.ID,
		CreatedAt: formatTime(c.CreatedAt),
		UpdatedAt: formatTime(c.UpdatedAt),
		Body:      c.Body,
		Author:    NewProfile(c.Author, false),
	}
}

// NewComments luôn trả slice khác nil.
func NewComments(list []models.Comment) []Comment {
	out := make([]Comment, 0, len(list))
	for _, c := range list {
		out = append(out, NewComment(c))
	}
	return out
}
