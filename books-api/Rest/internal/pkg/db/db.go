package db

import (
	"fmt"
	"log"
	"time"

	"github.com/krisctl/books/internal/pkg/configs"
	"github.com/pkg/errors"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type DatabasePool interface {
	SetMaxOpenConns(n int)
	SetConnMaxLifetime(d time.Duration)
	SetMaxIdleConns(n int)
	SetConnMaxIdleTime(d time.Duration)
}

func ProvideDBConn(config *configs.DatabaseConfig) (*gorm.DB, error) {
	dsu := config.DataSourceUrl
	dbConnection, err := gorm.Open(sqlite.Open(dsu), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("db connection error: %v", err)
	}

	sqlDB, err := dbConnection.DB()
	if err != nil {
		return nil, errors.WithMessage(err, "Setup.db.DB")
	}
	ConfigureDatabasePool(sqlDB, config.Connection)
	if err := sqlDB.Ping(); err != nil {
		return nil, errors.WithMessage(err, "Setup.sqlDB.Ping")
	}
	log.Println("Created DB connection pool", sqlDB.Stats().OpenConnections, sqlDB.Stats().MaxOpenConnections, sqlDB.Stats().InUse, sqlDB.Stats().Idle)
	return dbConnection, nil
}

func ConfigureDatabasePool(pool DatabasePool, connection configs.ConnectionPool) {
	pool.SetMaxOpenConns(connection.MaxOpenConnections)
	pool.SetConnMaxLifetime(time.Second * time.Duration(connection.MaxLifeTime))
	pool.SetMaxIdleConns(connection.MaxIdleConnections)
	pool.SetConnMaxIdleTime(time.Second * time.Duration(connection.MaxIdleTime))
}
