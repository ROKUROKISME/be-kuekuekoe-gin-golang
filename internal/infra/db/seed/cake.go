package seed

import (
	"be-kuekuekoe/internal/models"
	"log"

	"gorm.io/gorm"
)

func CakeSeeder(db *gorm.DB) {
	cakes := []models.Cakes{
		{CategoryID: 1, Name: "Donuts Cheese", Price: 8000, Stock: 20, Image: "uploads/cakes/example.jpeg"},
	}

	for _, c := range cakes {
		var exist models.Cakes
		if err := db.Where("name = ?", c.Name).First(&exist).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				if err := db.Create(&c).Error; err != nil {
					log.Printf("gagal membuat Cake %s: %v\n", c.Name, err)
				} else {
					log.Printf("✅ Cake %s berhasil dibuat\n", c.Name)
				}
			}
		}
	}
}
