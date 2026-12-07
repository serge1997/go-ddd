package commentdto

type CommentCreateDTO struct {
	Content string `json:"content" validate:"required"`
	PostId  int    `json:"post_id" validate:"required"`
}
