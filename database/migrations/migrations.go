package migrations

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB(dsn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

func RunMigrations(db *gorm.DB, migrationsPath string) error {
	// Implementasi migrasi SQL manual jika perlu
	return nil // dummy, sesuaikan dengan kebutuhan
}
