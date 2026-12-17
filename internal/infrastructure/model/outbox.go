package model

import (
	"time"

	"github.com/serge1997/go-ddd/internal/domain/outbox"
	"gorm.io/datatypes"
)

type OutboxModel struct {
	Id          int            `gorm:"primaryKey;size:36"`
	Status      string         `gorm:"size:20;index"`
	Model       string         `gorm:"size:100"`
	Payload     datatypes.JSON `gorm:"type:json"`
	CompletedAt *time.Time
	CreatedAt   time.Time
}

func (o *OutboxModel) TableName() string {
	return "outbox"
}

func NewOutboxModel(o *outbox.Outbox) *OutboxModel {
	return &OutboxModel{
		Id:          o.Id,
		Status:      o.Status.String(),
		Model:       o.Model,
		Payload:     o.Payload,
		CompletedAt: o.CompletedAt,
		CreatedAt:   o.CreatedAt,
	}
}
