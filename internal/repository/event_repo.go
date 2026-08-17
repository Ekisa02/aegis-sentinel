package repository

import (
	"context"

	"github.com/your-org/aegis-sentinel/internal/models"
	"gorm.io/gorm"
)

type EventRepository interface {
	Create(ctx context.Context, e *models.NetworkEvent) error
	List(ctx context.Context, anomalous *bool, limit int) ([]models.NetworkEvent, error)
}

type eventRepository struct { db *gorm.DB }

func NewEventRepository(db *gorm.DB) EventRepository { return &eventRepository{db: db} }

func (r *eventRepository) Create(ctx context.Context, e *models.NetworkEvent) error {
	return r.db.WithContext(ctx).Create(e).Error
}

func (r *eventRepository) List(ctx context.Context, anomalous *bool, limit int) ([]models.NetworkEvent, error) {
	q := r.db.WithContext(ctx).Model(&models.NetworkEvent{})
	if anomalous != nil {
		q = q.Where("is_anomalous = ?", *anomalous)
	}
	if limit <= 0 || limit > 1000 { limit = 100 }
	var out []models.NetworkEvent
	if err := q.Order("created_at desc").Limit(limit).Find(&out).Error; err != nil {
		return nil, err
	}
	return out, nil
}
