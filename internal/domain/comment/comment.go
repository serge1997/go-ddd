package comment

import (
	"time"

	"github.com/serge1997/go-ddd/internal/application/dto/commentdto"
)

type Comment struct {
	Id        int
	Content   string
	AuthorId  int
	PostId    int
	CreatedAt time.Time
}

func New(dto commentdto.CommentCreateDTO, authorId int) *Comment {
	return &Comment{
		Content:   dto.Content,
		AuthorId:  authorId,
		PostId:    dto.PostId,
		CreatedAt: time.Now(),
	}
}

func Restore(row commentdto.Row) *Comment {
	return &Comment{row.Id, row.Content, row.AuthorId, row.PostId, row.CreatedAt}
}
