package provider

import (
	"github.com/serge1997/go-ddd/internal/domain/comment"
	"github.com/serge1997/go-ddd/internal/domain/outbox"
	"github.com/serge1997/go-ddd/internal/domain/post"
	"github.com/serge1997/go-ddd/internal/domain/user"
	"github.com/serge1997/go-ddd/internal/infrastructure/repository"
	"gorm.io/gorm"
)

type InfraProvider struct {
	User    user.Repository
	Post    post.Repository
	Comment comment.Repository
	Outbox  outbox.OutboxRepository
}

func NewInfraProvider(db *gorm.DB) (*InfraProvider, error) {
	infra := &InfraProvider{}
	infra.Outbox = repository.NewOutboxRepository(db)
	infra.User = repository.NewUserRepository(db)
	infra.Post = repository.NewPostRepository(db, infra.Outbox)
	infra.Comment = repository.NewCommentRepository(db)
	infra.Outbox = repository.NewOutboxRepository(db)
	return infra, nil
}
