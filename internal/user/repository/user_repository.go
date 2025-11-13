package repository

import (
	"be-kuekuekoe/internal/infra/db"
	"be-kuekuekoe/internal/models"
	"be-kuekuekoe/internal/user/entity"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type UserRepository interface {
	GetAll() ([]entity.User, error)
	GetByID(id int) (*entity.User, error)
	GetByUsername(username string) (*entity.User, error)
	GetByName(name string) ([]entity.User, error)
	Create(user *entity.User) (*entity.User, error)
	Update(id int, user *entity.User) (*entity.User, error)
	Delete(id int) error
}

type userRepository struct {
	db    *gorm.DB
	Log   *logrus.Logger
	redis *redis.Client
}

func NewUserRepository(db *gorm.DB, logger *logrus.Logger, redis *redis.Client) UserRepository {
	return &userRepository{
		db:    db,
		Log:   logger,
		redis: redis}
}

func (r *userRepository) GetAll() ([]entity.User, error) {
	cacheKey := "users:all"

	// 1️⃣ Cek cache dulu
	val, err := r.redis.Get(db.Ctx, cacheKey).Result()
	if err == nil && val != "" {
		var cached []entity.User
		if err := json.Unmarshal([]byte(val), &cached); err == nil {
			fmt.Println("✅ Data user diambil dari Redis")
			return cached, nil
		}
	}

	// 2️⃣ Kalau tidak ada di cache, ambil dari DB
	var models []models.User
	if err := r.db.Find(&models).Error; err != nil {
		// r.Log.Warnf("Invalid get data : %+v", err)
		return nil, err
	}

	var users []entity.User
	for _, m := range models {
		users = append(users, entity.User{
			ID:        m.ID,
			Username:  m.Username,
			Name:      m.Name,
			JK:        string(m.JK),
			Password:  m.Password,
			Role:      string(m.Role),
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		})
	}

	// 3️⃣ Simpan ke Redis
	data, _ := json.Marshal(users)
	if err := r.redis.Set(db.Ctx, cacheKey, data, 5*time.Minute).Err(); err != nil {
		r.Log.Warnf("Invalid save data : %+v", err)
		fmt.Println("❌ Gagal simpan cache Redis:", err)
	} else {
		fmt.Println("✅ Cache Redis disimpan:", cacheKey)
	}

	return users, nil
}

func (r *userRepository) GetByID(id int) (*entity.User, error) {
	var m models.User
	if err := r.db.First(&m, id).Error; err != nil {
		r.Log.Warnf("Invalid get by ID data : %+v", err)
		return nil, err
	}

	return &entity.User{
		ID:       m.ID,
		Username: m.Username,
		Name:     m.Name,
		JK:       string(m.JK),
		Role:     string(m.Role),
	}, nil
}

func (r *userRepository) GetByName(name string) ([]entity.User, error) {
	var models []models.User
	if err := r.db.Find(&models).Error; err != nil {
		return nil, err
	}
	var users []entity.User
	for _, m := range models {
		users = append(users, entity.User{
			ID:       m.ID,
			Username: m.Username,
			Name:     m.Name,
			JK:       string(m.JK),
			Role:     string(m.Role),
		})
	}

	return users, nil
}

func (r *userRepository) GetByUsername(username string) (*entity.User, error) {
	var m models.User
	if err := r.db.Where("username = ?", username).First(&m).Error; err != nil {
		return nil, err
	}
	return &entity.User{
		ID:       m.ID,
		Username: m.Username,
		Name:     m.Name,
		Role:     string(m.Role),
		JK:       string(m.JK),
	}, nil
}

func (r *userRepository) Create(user *entity.User) (*entity.User, error) {
	m := models.User{
		Username: user.Username,
		Name:     user.Name,
		JK:       models.JK(user.JK),
		Password: user.Password,
		Role:     models.Role(user.Role),
	}
	if err := r.db.Create(&m).Error; err != nil {
		return nil, err
	}
	user.ID = m.ID
	return user, nil
}

func (r *userRepository) Update(id int, user *entity.User) (*entity.User, error) {

	var m models.User
	if err := r.db.First(&m, id).Error; err != nil {
		return nil, err
	}

	m.Username = user.Username
	m.Name = user.Name
	m.JK = models.JK(user.JK)
	m.Password = user.Password
	m.Role = models.Role(user.Role)

	if err := r.db.Save(&m).Error; err != nil {
		return nil, err
	}

	m.ID = user.ID
	// mapping manual ke entity
	updatedUser := &entity.User{
		ID:       m.ID,
		Username: m.Username,
		Name:     m.Name,
		JK:       string(m.JK), // kalau beda tipe
		Password: m.Password,
		Role:     string(m.Role),
	}

	// Hapus cache Redis
	if err := r.redis.Del(context.Background(), "users:all").Err(); err != nil {
		log.Println("failed to delete cache:", err)
	}

	return updatedUser, nil
}

func (r *userRepository) Delete(id int) error {
	// return r.db.Delete(&models.User{}, id).Error
	if err := r.db.Delete(&models.User{}, id).Error; err != nil {
		return err
	}

	// Hapus cache Redis
	if err := r.redis.Del(context.Background(), "users:all").Err(); err != nil {
		log.Println("failed to delete cache:", err)
	}

	return nil
}
