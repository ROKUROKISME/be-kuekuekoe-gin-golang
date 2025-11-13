package seed

import (
	"be-kuekuekoe/internal/models"
	"be-kuekuekoe/internal/util"
	"log"

	"gorm.io/gorm"
)

// func HashPassword(password string) (string, error) {
// 	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
// 	return string(bytes), err
// }

func UserSeeder(db *gorm.DB) {
	users := []models.User{
		{Username: "admin", Name: "Super Admin", JK: "L", Password: "12345", Role: "SU"},
		{Username: "rokurok", Name: "Rokurok", JK: "L", Password: "12345", Role: "Admin"},
	}

	for _, u := range users {
		// hash password sebelum create
		hashed, err := util.HashPassword(u.Password)
		if err != nil {
			log.Printf("gagal hash password untuk user %s: %v\n", u.Username, err)
			continue
		}
		u.Password = hashed
		// cek apakah sudah ada
		var exist models.User
		if err := db.Where("username = ?", u.Username).First(&exist).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				if err := db.Create(&u).Error; err != nil {
					log.Printf("gagal membuat user %s: %v\n", u.Username, err)
				} else {
					log.Printf("user %s berhasil dibuat\n", u.Username)
				}
			}
		}
	}
}
