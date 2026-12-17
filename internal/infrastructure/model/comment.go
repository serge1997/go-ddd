package model

import (
	"time"

	"github.com/serge1997/go-ddd/internal/domain/comment"
)

type CommentModel struct {
	Id        int `gorm:"primaryKey"`
	Content   string
	AuthorId  int        `gorm:"column:author_id"`
	PostId    int        `gorm:"column:post_id"`
	CreatedAt time.Time  `gorm:"colum:created_at"`
	UpdatedAt *time.Time `gorm:"column:updated_at"`
	Author    UserModel  `gorm:"foreignKey:AuthorId"`
	Post      PostModel  `gorm:"foreignKey:PostId"`
}

func (c CommentModel) TableName() string {
	return "comments"
}

func NewCommentModel(c *comment.Comment) *CommentModel {
	return &CommentModel{
		Id:        c.Id,
		AuthorId:  c.AuthorId,
		Content:   c.Content,
		CreatedAt: c.CreatedAt,
	}
}
