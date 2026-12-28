package presenter

// Các kiểu dưới đây là khung bọc ngoài của response theo RealWorld; chúng cũng
// là schema mà Swagger hiển thị.

// UserResponse bọc một User.
type UserResponse struct {
	User User `json:"user"`
}

// ArticleResponse bọc một bài viết.
type ArticleResponse struct {
	Article Article `json:"article"`
}

// ArticlesResponse là một trang bài viết và tổng số bài khớp bộ lọc.
type ArticlesResponse struct {
	Articles      []ArticleSummary `json:"articles"`
	ArticlesCount int64            `json:"articlesCount"`
}

// CommentResponse bọc một comment.
type CommentResponse struct {
	Comment Comment `json:"comment"`
}

// CommentsResponse là danh sách comment.
type CommentsResponse struct {
	Comments []Comment `json:"comments"`
}

// ProfileResponse bọc một profile.
type ProfileResponse struct {
	Profile Profile `json:"profile"`
}

// TagsResponse là danh sách tag.
type TagsResponse struct {
	Tags []string `json:"tags"`
}
