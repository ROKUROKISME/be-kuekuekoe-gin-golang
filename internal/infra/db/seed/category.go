package seed

import (
	"be-kuekuekoe/internal/models"
	"log"

	"gorm.io/gorm"
)

func CategorySeeder(db *gorm.DB) {
	categories := []models.Category{
		{Name: "Cookie"},
		{Name: "Donats"},
	}

	for _, c := range categories {
		var exist models.Category
		if err := db.Where("name = ?", c.Name).First(&exist).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				if err := db.Create(&c).Error; err != nil {
					log.Printf("gagal membuat kategori %s: %v\n", c.Name, err)
				} else {
					log.Printf("✅ kategori %s berhasil dibuat\n", c.Name)
				}
			}
		}
	}
}
