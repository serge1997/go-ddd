package repository

import (
	"github.com/serge1997/go-ddd/internal/domain/outbox"
	"golang.org/x/net/context"
	"gorm.io/gorm"
)

type outboxRepository struct {
	db *gorm.DB
}

func NewOutboxRepository(db *gorm.DB) outboxRepository {
	return outboxRepository{db}
}

func (o outboxRepository) Save(ctx context.Context, outbox outbox.Outbox) (outbox.Outbox, error) {
	return outbox, nil
}
func (o outboxRepository) FindPending(ctx context.Context) ([]outbox.Outbox, error) {
	obx := []outbox.Outbox{}
	return obx, nil
}
