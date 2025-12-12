package config

import (
	"log"
	// "warungkita/internal/models"

	"gorm.io/gorm"
)

//@config:migration-begin
func RunMigrations(db *gorm.DB) error {
	log.Println("✅ Skipping database migrations. Schema is managed manually.")
	
	/*
	log.Println("🔄 Running database migrations...")

	err := db.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Product{},
		&models.Order{},
		&models.OrderItem{},
	)

	if err != nil {
		return err
	}

	log.Println("✅ Migrations completed successfully")
	*/
	return nil
}
//@config:migration-end
