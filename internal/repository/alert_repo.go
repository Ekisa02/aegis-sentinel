package repository

import (
	"context"

	"github.com/your-org/aegis-sentinel/internal/models"
	"gorm.io/gorm"
)

type AlertRepository interface {
	Create(ctx context.Context, a *models.Alert) error
	List(ctx context.Context, status string, limit int) ([]models.Alert, error)
	UpdateStatus(ctx context.Context, id uint, status string) error
}

type alertRepository struct { db *gorm.DB }

func NewAlertRepository(db *gorm.DB) AlertRepository { return &alertRepository{db: db} }

func (r *alertRepository) Create(ctx context.Context, a *models.Alert) error {
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *alertRepository) List(ctx context.Context, status string, limit int) ([]models.Alert, error) {
	q := r.db.WithContext(ctx).Model(&models.Alert{}).Preload("Event")
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if limit <= 0 || limit > 1000 { limit = 100 }
	var out []models.Alert
	if err := q.Order("created_at desc").Limit(limit).Find(&out).Error; err != nil {
		return nil, err
	}
	return out, nil
}

func (r *alertRepository) UpdateStatus(ctx context.Context, id uint, status string) error {
	return r.db.WithContext(ctx).Model(&models.Alert{}).Where("id = ?", id).Update("status", status).Error
}
