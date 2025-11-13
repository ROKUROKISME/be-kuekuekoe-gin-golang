package repository

import (
	"be-kuekuekoe/internal/cake/entity"
	"be-kuekuekoe/internal/infra/db"
	"be-kuekuekoe/internal/models"
	"be-kuekuekoe/pkg/helper"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type CakeRepository interface {
	GetAll() ([]entity.Cake, error)
	GetByID(id int) (*entity.Cake, error)
	GetByCakeName(name string) (*entity.Cake, error)
	GetByName(name string) ([]entity.Cake, error)
	Create(cake *entity.Cake) (*entity.Cake, error)
	Update(id int, cake *entity.Cake) (*entity.Cake, error)
	Delete(id int) error
	SaveFile(file *multipart.FileHeader) (string, error)
}

type cakeRepository struct {
	db    *gorm.DB
	Log   *logrus.Logger
	redis *redis.Client
}

func NewCakeRepository(db *gorm.DB, logger *logrus.Logger, redis *redis.Client) CakeRepository {
	return &cakeRepository{
		db:    db,
		Log:   logger,
		redis: redis}
}

func (r *cakeRepository) GetAll() ([]entity.Cake, error) {
	cacheKey := "cakes:all"

	// 1️⃣ Cek cache dulu
	val, err := r.redis.Get(db.Ctx, cacheKey).Result()
	if err == nil && val != "" {
		var cached []entity.Cake
		if err := json.Unmarshal([]byte(val), &cached); err == nil {
			fmt.Println("✅ Data cake diambil dari Redis")
			return cached, nil
		}
	}

	// 2️⃣ Kalau tidak ada di cache, ambil dari DB
	var models []models.Cakes
	// ini dengan relasi ke category
	if err := r.db.Preload("Category").Find(&models).Error; err != nil {
		return nil, err
	}
	// ini tanpa relasi
	// if err := r.db.Find(&models).Error; err != nil {
	// 	return nil, err
	// }

	var cakes []entity.Cake

	for _, m := range models {
		cakes = append(cakes, entity.Cake{
			ID:         m.ID,
			CategoryID: m.CategoryID,
			Name:       m.Name,
			Price:      int(m.Price),
			Stock:      int16(m.Stock),
			Image:      m.Image,
			CreatedAt:  m.CreatedAt,
			UpdatedAt:  m.UpdatedAt,

			Category: entity.Category{
				ID:   m.Category.ID,
				Name: m.Category.Name,
			},
		})
	}

	// 3️⃣ Simpan ke Redis
	data, _ := json.Marshal(cakes)
	if err := r.redis.Set(db.Ctx, cacheKey, data, 5*time.Minute).Err(); err != nil {
		r.Log.Warnf("Invalid save data : %+v", err)
		fmt.Println("❌ Gagal simpan cache Redis:", err)
	} else {
		fmt.Println("✅ Cache Redis disimpan:", cacheKey)
	}

	return cakes, nil
}

func (r *cakeRepository) GetByID(id int) (*entity.Cake, error) {

	var m models.Cakes
	if err := r.db.Preload("Category").First(&m, id).Error; err != nil {
		r.Log.Warnf("Invalid get by ID data : %+v", err)
		return nil, err
	}

	return &entity.Cake{
		ID:         m.ID,
		CategoryID: m.CategoryID,
		Name:       m.Name,
		Price:      int(m.Price),
		Stock:      int16(m.Stock),
		Image:      m.Image,
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt,

		Category: entity.Category{
			ID:   m.Category.ID,
			Name: m.Category.Name,
		},
	}, nil
}

func (r *cakeRepository) GetByName(name string) ([]entity.Cake, error) {
	var models []models.Cakes
	// if err := r.db.Find(&models).Error; err != nil {
	// 	return nil, err
	// }

	err := r.db.Preload("Category").Where("name LIKE ?", "%"+name+"%").Find(&models).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	var cakes []entity.Cake
	for _, m := range models {
		cakes = append(cakes, entity.Cake{
			ID:         m.ID,
			CategoryID: m.CategoryID,
			Name:       m.Name,
			Price:      int(m.Price),
			Stock:      int16(m.Stock),
			Image:      m.Image,
			CreatedAt:  m.CreatedAt,
			UpdatedAt:  m.UpdatedAt,

			Category: entity.Category{
				ID:   m.Category.ID,
				Name: m.Category.Name,
			},
		})
	}

	return cakes, nil
}

func (r *cakeRepository) GetByCakeName(name string) (*entity.Cake, error) {

	var m models.Cakes
	// if err := r.db.Where("name = ?", name).First(&m).Error; err != nil {
	// 	return nil, err
	// }

	err := r.db.Where("name = ?", name).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // <— berarti belum ada data dengan nama itu
		}
		return nil, err // <— error database lain tetap dikembalikan
	}

	return &entity.Cake{
		ID:         m.ID,
		CategoryID: m.CategoryID,
		Name:       m.Name,
		Price:      int(m.Price),
		Stock:      int16(m.Stock),
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt,
	}, nil
}

func (r *cakeRepository) Create(cake *entity.Cake) (*entity.Cake, error) {
	m := models.Cakes{
		CategoryID: cake.CategoryID,
		Name:       cake.Name,
		Price:      int(cake.Price),
		Stock:      int16(cake.Stock),
		Image:      cake.Image,
	}
	if err := r.db.Create(&m).Error; err != nil {
		return nil, err
	}
	cake.ID = m.ID

	// Hapus cache Redis
	if err := r.redis.Del(context.Background(), "cakes:all").Err(); err != nil {
		// log error tapi jangan gangu proses utama
		log.Println("failed to delete cache:", err)
	}
	return cake, nil
}

func (r *cakeRepository) Update(id int, cake *entity.Cake) (*entity.Cake, error) {

	var m models.Cakes
	if err := r.db.First(&m, id).Error; err != nil {
		return nil, err
	}

	m.CategoryID = cake.CategoryID
	m.Name = cake.Name
	m.Price = int(cake.Price)
	m.Stock = cake.Stock
	m.Image = cake.Image

	if err := r.db.Save(&m).Error; err != nil {
		return nil, err
	}

	m.ID = cake.ID
	// mapping manual ke entity
	updatedCake := &entity.Cake{
		ID:         m.ID,
		CategoryID: m.CategoryID,
		Name:       m.Name,
		Price:      int(m.Price),
		Stock:      int16(m.Stock),
		Image:      m.Image,
	}

	// Hapus cache Redis
	if err := r.redis.Del(context.Background(), "cakes:all").Err(); err != nil {
		log.Println("failed to delete cache:", err)
	}

	return updatedCake, nil
}

func (r *cakeRepository) Delete(id int) error {
	if err := r.db.Delete(&models.Cakes{}, id).Error; err != nil {
		return err
	}

	// Hapus cache Redis
	if err := r.redis.Del(context.Background(), "cakes:all").Err(); err != nil {
		// log error tapi jangan gangu proses utama
		log.Println("failed to delete cache:", err)
	}

	return nil
}

func (r *cakeRepository) SaveFile(file *multipart.FileHeader) (string, error) {
	uploadDir := "./uploads/cakes"

	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
			return "", err
		}
	}

	// Buat nama unik
	ext := filepath.Ext(file.Filename)
	newFileName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	filePath := filepath.Join(uploadDir, newFileName)

	// Simpan file
	if err := helper.SaveFile(file, filePath); err != nil {
		return "", err
	}

	return filePath, nil
}
