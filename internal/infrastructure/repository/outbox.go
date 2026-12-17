package repository

import (
	"github.com/serge1997/go-ddd/internal/domain/outbox"
	"github.com/serge1997/go-ddd/internal/infrastructure/model"
	"golang.org/x/net/context"
	"gorm.io/gorm"
)

type outboxRepository struct {
	db *gorm.DB
}

func NewOutboxRepository(db *gorm.DB) outboxRepository {
	return outboxRepository{db}
}

func (o outboxRepository) Save(ctx context.Context, p *outbox.OutboxCreatePayload) (*outbox.Outbox, error) {
	outbx, err := outbox.New(p.Model, p.Payload)
	if err != nil {
		return nil, err
	}
	if err = o.db.WithContext(ctx).Save(model.NewOutboxModel(outbx)).Error; err != nil {
		return nil, err
	}
	return outbx, nil
}
func (o outboxRepository) FindPending(ctx context.Context, model string) ([]outbox.Outbox, error) {
	obx := []outbox.Outbox{}
	err := o.db.Table("outbox").Find(&obx, "model = ? and status = ?", model, outbox.PENDING.String()).Error
	if err != nil {
		return obx, err
	}
	return obx, nil
}
