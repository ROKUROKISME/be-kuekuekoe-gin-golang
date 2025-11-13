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

func CustomerSeeder(db *gorm.DB) {
	datas := []models.Customer{
		{Username: "frans", Name: "Lie Frans Febrianto", JK: "L", Email: "rokurokisme@gmail.com", Phone: "082158252231", Password: "12345"},
		{Username: "liken", Name: "Liu Li Kien", JK: "P", Email: "liulikien@gmail.com", Phone: "081257268348", Password: "12345"},
	}

	for _, u := range datas {
		// hash password sebelum create
		hashed, err := util.HashPassword(u.Password)
		if err != nil {
			log.Printf("gagal hash password untuk user %s: %v\n", u.Username, err)
			continue
		}
		u.Password = hashed
		// cek apakah sudah ada
		var exist models.Customer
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
