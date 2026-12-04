package database

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"

	"ActiveOne/internal/configs"
	"ActiveOne/internal/domain"
)

func InitGormDB(dsn string) (*gorm.DB, error) {
	logLevel := gormLogger.Error
	if configs.AppSettings.AppParams.Debug {
		logLevel = gormLogger.Warn
	}
	return gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLogger.Default.LogMode(logLevel),
	})
}

// RunMigrations создаёт таблицы по моделям. Порядок важен: сначала справочники,
// потом таблицы, которые на них ссылаются.
func RunMigrations(db *gorm.DB) error {
	err := db.AutoMigrate(
		&domain.Department{},
		&domain.SubDepartment{},
		&domain.Position{},
		&domain.Employee{},
		&domain.RefreshToken{},
	)
	if err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}
	return nil
}
