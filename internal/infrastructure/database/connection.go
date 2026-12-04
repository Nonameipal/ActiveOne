package database

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"time"

	"gorm.io/gorm"

	"ActiveOne/internal/configs"
	"ActiveOne/internal/logger"
)

func InitConnection(ctx context.Context) (*gorm.DB, error) {
	params := configs.AppSettings.PostgresParams

	// url.URL экранирует спецсимволы в пароле, fmt.Sprintf этого не делает.
	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(params.User, params.Password),
		Host:     net.JoinHostPort(params.Host, params.Port),
		Path:     "/" + params.Database,
		RawQuery: "sslmode=" + url.QueryEscape(params.SSLMode),
	}

	gormDB, err := InitGormDB(dsn.String())
	if err != nil {
		return nil, fmt.Errorf("init gorm: %w", err)
	}

	sqlDB, err := gormDB.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(pingCtx); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("postgres ping: %w", err)
	}
	logger.GetLogger().Info().Str("host", params.Host).Str("db", params.Database).Msg("postgres connection established")

	if params.AutoMigrate {
		if err := RunMigrations(gormDB); err != nil {
			_ = sqlDB.Close()
			return nil, err
		}
		logger.GetLogger().Info().Msg("GORM migrations applied successfully")
	}

	return gormDB, nil
}

func CloseConnection(db *gorm.DB) {
	if db != nil {
		if sqlDB, err := db.DB(); err == nil && sqlDB != nil {
			_ = sqlDB.Close()
		}
	}
}
