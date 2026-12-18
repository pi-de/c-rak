package database

import (
    "nex/internal/config"

    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
)

func Connect(cfg *config.Config) (*gorm.DB, error) {
    return gorm.Open(sqlite.Open(cfg.DatabasePath), &gorm.Config{})
}

func Migrate(db *gorm.DB) error {
    return db.AutoMigrate(
        &User{},
        &Device{},
    )
}
