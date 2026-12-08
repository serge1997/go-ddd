package provider

import (
	"github.com/serge1997/go-ddd/internal/domain/comment"
	"github.com/serge1997/go-ddd/internal/domain/post"
	"github.com/serge1997/go-ddd/internal/domain/user"
	"github.com/serge1997/go-ddd/internal/infrastructure/repository"
	"gorm.io/gorm"
)

type infraProvider struct {
	User    user.Repository
	Post    post.Repository
	Comment comment.Repository
}

func NewInfraProvider(db *gorm.DB) (*infraProvider, error) {
	infra := &infraProvider{}
	infra.User = repository.NewUserRepository(db)
	infra.Post = repository.NewPostRepository(db)
	infra.Comment = repository.NewCommentRepository(db)
	return infra, nil
}
