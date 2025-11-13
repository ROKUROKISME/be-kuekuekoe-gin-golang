package db

import (
	"be-kuekuekoe/internal/models"

	"log"
)

func Migrate() {

	// INI DROP TABLE
	err := DB.Migrator().DropTable(
		&models.User{},
		&models.Category{},
		&models.Cakes{},
		&models.Customer{},
		&models.Order{},
		&models.OrderDetail{},
	)
	if err != nil {
		log.Fatalf("❌ Drop table failed: %v", err)
	}
	log.Println("✅ Sukses Drop All Table!")

	// INI MIGRATE
	err = DB.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Cakes{},
		&models.Customer{},
		&models.Order{},
		&models.OrderDetail{},
	)
	if err != nil {
		log.Fatalf("migration failed: %v", err)
	}
	log.Println("✅ Migration success!")

	Seed()

}
