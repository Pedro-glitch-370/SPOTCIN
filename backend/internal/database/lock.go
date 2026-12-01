package database

import "gorm.io/gorm"

func WithAdvisoryLock(db *gorm.DB, key int64, fn func() error) error {
	if db.Dialector.Name() != "postgres" {
		return fn()
	}
	return db.Connection(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_lock(?)", key).Error; err != nil {
			return err
		}
		defer tx.Exec("SELECT pg_advisory_unlock(?)", key)
		return fn()
	})
}