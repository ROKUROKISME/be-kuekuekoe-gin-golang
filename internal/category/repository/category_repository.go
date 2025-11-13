package repository

import (
	"be-kuekuekoe/internal/category/entity"
	"be-kuekuekoe/internal/infra/db"
	"be-kuekuekoe/internal/models"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type CategoryRepository interface {
	GetAll() ([]entity.Category, error)
	GetByID(id int) (*entity.Category, error)
	GetByCategoryname(categoryname string) (*entity.Category, error)
	GetByName(name string) ([]entity.Category, error)
	Create(category *entity.Category) (*entity.Category, error)
	Update(id int, category *entity.Category) (*entity.Category, error)
	Delete(id int) error
}

type categoryRepository struct {
	db    *gorm.DB
	Log   *logrus.Logger
	redis *redis.Client
}

func NewCategoryRepository(db *gorm.DB, logger *logrus.Logger, redis *redis.Client) CategoryRepository {
	return &categoryRepository{
		db:    db,
		Log:   logger,
		redis: redis}
}

func (r *categoryRepository) GetAll() ([]entity.Category, error) {
	cacheKey := "categories:all"

	// 1️⃣ Cek cache dulu
	val, err := r.redis.Get(db.Ctx, cacheKey).Result()
	if err == nil && val != "" {
		var cached []entity.Category
		if err := json.Unmarshal([]byte(val), &cached); err == nil {
			fmt.Println("✅ Data category diambil dari Redis")
			return cached, nil
		}
	}

	// 2️⃣ Kalau tidak ada di cache, ambil dari DB
	var models []models.Category
	if err := r.db.Find(&models).Error; err != nil {
		// r.Log.Warnf("Invalid get data : %+v", err)
		return nil, err
	}

	var categorys []entity.Category
	for _, m := range models {
		categorys = append(categorys, entity.Category{
			ID:        m.ID,
			Name:      m.Name,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		})
	}

	// 3️⃣ Simpan ke Redis
	data, _ := json.Marshal(categorys)
	if err := r.redis.Set(db.Ctx, cacheKey, data, 5*time.Minute).Err(); err != nil {
		r.Log.Warnf("Invalid save data : %+v", err)
		fmt.Println("❌ Gagal simpan cache Redis:", err)
	} else {
		fmt.Println("✅ Cache Redis disimpan:", cacheKey)
	}

	return categorys, nil
}

func (r *categoryRepository) GetByID(id int) (*entity.Category, error) {
	var m models.Category
	if err := r.db.First(&m, id).Error; err != nil {
		r.Log.Warnf("Invalid get by ID data : %+v", err)
		return nil, err
	}
	return &entity.Category{
		ID:   m.ID,
		Name: m.Name,
	}, nil
}

func (r *categoryRepository) GetByName(name string) ([]entity.Category, error) {
	var models []models.Category
	if err := r.db.Find(&models).Error; err != nil {
		return nil, err
	}
	var categorys []entity.Category
	for _, m := range models {
		categorys = append(categorys, entity.Category{
			ID:   m.ID,
			Name: m.Name,
		})
	}

	return categorys, nil
}

func (r *categoryRepository) GetByCategoryname(name string) (*entity.Category, error) {
	var m models.Category
	if err := r.db.Where("name = ?", name).First(&m).Error; err != nil {
		return nil, err
	}
	return &entity.Category{
		ID:   m.ID,
		Name: m.Name,
	}, nil
}

func (r *categoryRepository) Create(category *entity.Category) (*entity.Category, error) {
	m := models.Category{
		Name: category.Name,
	}
	if err := r.db.Create(&m).Error; err != nil {
		return nil, err
	}
	category.ID = m.ID

	if err := r.redis.Del(context.Background(), "categories:all").Err(); err != nil {
		// log error tapi jangan gangu proses utama
		log.Println("failed to delete cache:", err)
	}
	return category, nil
}

func (r *categoryRepository) Update(id int, category *entity.Category) (*entity.Category, error) {

	var m models.Category
	if err := r.db.First(&m, id).Error; err != nil {
		return nil, err
	}

	m.Name = category.Name

	if err := r.db.Save(&m).Error; err != nil {
		return nil, err
	}

	m.ID = category.ID
	// mapping manual ke entity
	updatedCategory := &entity.Category{
		ID:   m.ID,
		Name: m.Name,
	}

	// Hapus cache Redis
	if err := r.redis.Del(context.Background(), "categories:all").Err(); err != nil {
		// log error tapi jangan gangu proses utama
		log.Println("failed to delete cache:", err)
	}

	return updatedCategory, nil
}

func (r *categoryRepository) Delete(id int) error {
	// return r.db.Delete(&models.Category{}, id).Error
	if err := r.db.Delete(&models.Category{}, id).Error; err != nil {
		return err
	}

	// Hapus cache Redis
	if err := r.redis.Del(context.Background(), "categories:all").Err(); err != nil {
		// log error tapi jangan gangu proses utama
		log.Println("failed to delete cache:", err)
	}

	return nil
}
