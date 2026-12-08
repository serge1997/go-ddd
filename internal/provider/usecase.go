package provider

import (
	"github.com/serge1997/go-ddd/internal/application/usecase/commentuc"
	"github.com/serge1997/go-ddd/internal/application/usecase/postuc"
	"github.com/serge1997/go-ddd/internal/application/usecase/useruc"
)

type usecaseProvider struct {
	User    useruc.UseCase
	Post    postuc.UseCase
	Comment commentuc.UseCase
}

func NewUseCaseProvider(infra *infraProvider) (*usecaseProvider, error) {
	uc := &usecaseProvider{}
	uc.User = useruc.New(infra.User)
	uc.Post = postuc.New(infra.Post, infra.User)
	uc.Comment = commentuc.New(infra.Comment)
	return uc, nil
}
