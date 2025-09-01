package database

import (
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const (
	RETRY_COUNT    = 5
	RETRY_DURATION = 5
)

func GetConnection(dsn string) (*gorm.DB, error) {
	count := 0
retry:
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		if count > RETRY_COUNT {
			return nil, err
		}
		count++
		time.Sleep(time.Second * RETRY_DURATION)
		goto retry
	}
	return db, nil
}
