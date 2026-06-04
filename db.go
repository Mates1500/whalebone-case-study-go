package main

import (
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"whalebone-case-study/api-server/internal/user"
)

func OpenDB(cfg Config) (*gorm.DB, error) {
	const maxAttempts = 10
	var (
		db  *gorm.DB
		err error
	)
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		db, err = gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
		if err == nil {
			break
		}
		if attempt == maxAttempts {
			return nil, fmt.Errorf("connect to database after %d attempts: %w", maxAttempts, err)
		}
		time.Sleep(time.Second)
	}
	if err := db.AutoMigrate(&user.User{}); err != nil {
		return nil, fmt.Errorf("auto-migrate: %w", err)
	}
	return db, nil
}
