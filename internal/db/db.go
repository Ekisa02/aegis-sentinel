package db

import (
	"fmt"

	"github.com/glebarez/sqlite"
	"github.com/your-org/aegis-sentinel/internal/config"
	"github.com/your-org/aegis-sentinel/internal/models"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(cfg *config.Config, lg *zap.Logger) (*gorm.DB, error) {
	var (
		db  *gorm.DB
		err error
	)
	gormCfg := &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)}
	switch cfg.DBDialect {
	case "sqlite":
		db, err = gorm.Open(sqlite.Open(cfg.DBDSN), gormCfg)
	case "postgres":
		db, err = gorm.Open(postgres.Open(cfg.DBDSN), gormCfg)
	default:
		return nil, fmt.Errorf("unsupported DB_DIALECT: %s", cfg.DBDialect)
	}
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&models.NetworkEvent{}, &models.Alert{}); err != nil {
		return nil, err
	}
	lg.Info("database connected and migrated", zap.String("dialect", cfg.DBDialect))
	return db, nil
}
