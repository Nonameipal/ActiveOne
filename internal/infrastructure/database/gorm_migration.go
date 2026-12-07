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

func RunMigrations(db *gorm.DB) error {
	err := db.AutoMigrate(
		&domain.Department{},
		&domain.SubDepartment{},
		&domain.Position{},
		&domain.Employee{},
		&domain.RefreshToken{},
		&domain.EmployeeRole{},
		&domain.RoleHistory{},
	)
	if err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}
	if err := db.Exec("UPDATE employees SET user_id = gen_random_uuid()::text WHERE user_id IS NULL").Error; err != nil {
		return fmt.Errorf("fill empty user_id: %w", err)
	}
	return nil
}
