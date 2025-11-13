package db

import (
	CakeSeeder "be-kuekuekoe/internal/infra/db/seed"
	CategorySeeder "be-kuekuekoe/internal/infra/db/seed"
	CustomerSeeder "be-kuekuekoe/internal/infra/db/seed"
	UserSeeder "be-kuekuekoe/internal/infra/db/seed"
	"log"
)

func Seed() {
	log.Println("🌱 Starting seeding data...")

	UserSeeder.UserSeeder(DB)
	CategorySeeder.CategorySeeder(DB)
	CustomerSeeder.CustomerSeeder(DB)
	CakeSeeder.CakeSeeder(DB)

	log.Println("✅ Seeding data selesai!")
}
