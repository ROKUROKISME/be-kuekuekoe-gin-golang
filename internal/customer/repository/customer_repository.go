package repository

import (
	"be-kuekuekoe/internal/customer/entity"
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

type CustomerRepository interface {
	GetAll() ([]entity.Customer, error)
	GetByID(id int) (*entity.Customer, error)
	GetByUsername(username string) (*entity.Customer, error)
	GetByName(name string) ([]entity.Customer, error)
	Create(customer *entity.Customer) (*entity.Customer, error)
	Update(id int, customer *entity.Customer) (*entity.Customer, error)
	Delete(id int) error
}

type customerRepository struct {
	db    *gorm.DB
	Log   *logrus.Logger
	redis *redis.Client
}

func NewUserRepository(db *gorm.DB, logger *logrus.Logger, redis *redis.Client) CustomerRepository {
	return &customerRepository{
		db:    db,
		Log:   logger,
		redis: redis}
}

func (r *customerRepository) GetAll() ([]entity.Customer, error) {
	cacheKey := "customers:all"

	// 1️⃣ Cek cache dulu
	val, err := r.redis.Get(db.Ctx, cacheKey).Result()
	if err == nil && val != "" {
		var cached []entity.Customer
		if err := json.Unmarshal([]byte(val), &cached); err == nil {
			fmt.Println("✅ Data customer diambil dari Redis")
			return cached, nil
		}
	}

	// 2️⃣ Kalau tidak ada di cache, ambil dari DB
	var models []models.Customer
	if err := r.db.Find(&models).Error; err != nil {
		// r.Log.Warnf("Invalid get data : %+v", err)
		return nil, err
	}

	var customers []entity.Customer
	for _, m := range models {
		customers = append(customers, entity.Customer{
			ID:        m.ID,
			Username:  m.Username,
			Name:      m.Name,
			JK:        string(m.JK),
			Email:     m.Email,
			Phone:     m.Phone,
			Password:  m.Password,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		})
	}

	// 3️⃣ Simpan ke Redis
	data, _ := json.Marshal(customers)
	if err := r.redis.Set(db.Ctx, cacheKey, data, 5*time.Minute).Err(); err != nil {
		r.Log.Warnf("Invalid save data : %+v", err)
		fmt.Println("❌ Gagal simpan cache Redis:", err)
	} else {
		fmt.Println("✅ Cache Redis disimpan:", cacheKey)
	}

	return customers, nil
}

func (r *customerRepository) GetByID(id int) (*entity.Customer, error) {
	var m models.Customer
	if err := r.db.First(&m, id).Error; err != nil {
		r.Log.Warnf("Invalid get by ID data : %+v", err)
		return nil, err
	}

	return &entity.Customer{
		ID:       m.ID,
		Username: m.Username,
		Name:     m.Name,
		JK:       string(m.JK),
		Email:    m.Email,
		Phone:    m.Phone,
	}, nil
}

func (r *customerRepository) GetByName(name string) ([]entity.Customer, error) {
	var models []models.Customer
	if err := r.db.Find(&models).Error; err != nil {
		return nil, err
	}
	var customers []entity.Customer
	for _, m := range models {
		customers = append(customers, entity.Customer{
			ID:       m.ID,
			Username: m.Username,
			Name:     m.Name,
			JK:       string(m.JK),
			Email:    m.Email,
			Phone:    m.Phone,
		})
	}

	return customers, nil
}

func (r *customerRepository) GetByUsername(username string) (*entity.Customer, error) {
	var m models.Customer
	if err := r.db.Where("username = ?", username).First(&m).Error; err != nil {
		return nil, err
	}
	return &entity.Customer{
		ID:       m.ID,
		Username: m.Username,
		Name:     m.Name,
		JK:       string(m.JK),
		Email:    m.Email,
		Phone:    m.Phone,
	}, nil
}

func (r *customerRepository) Create(customer *entity.Customer) (*entity.Customer, error) {
	m := models.Customer{
		Username: customer.Username,
		Name:     customer.Name,
		JK:       models.JK(customer.JK),
		Password: customer.Password,
		Email:    customer.Email,
		Phone:    customer.Phone,
	}
	if err := r.db.Create(&m).Error; err != nil {
		return nil, err
	}
	customer.ID = m.ID
	return customer, nil
}

func (r *customerRepository) Update(id int, customer *entity.Customer) (*entity.Customer, error) {

	var m models.Customer
	if err := r.db.First(&m, id).Error; err != nil {
		return nil, err
	}

	m.Username = customer.Username
	m.Name = customer.Name
	m.JK = models.JK(customer.JK)
	m.Email = customer.Email
	m.Phone = customer.Phone
	m.Password = customer.Password

	if err := r.db.Save(&m).Error; err != nil {
		return nil, err
	}

	m.ID = customer.ID
	// mapping manual ke entity
	updatedUser := &entity.Customer{
		ID:       m.ID,
		Username: m.Username,
		Name:     m.Name,
		JK:       string(m.JK), // kalau beda tipe
		Email:    m.Email,
		Phone:    m.Phone,
		Password: m.Password,
	}

	// Hapus cache Redis
	if err := r.redis.Del(context.Background(), "customers:all").Err(); err != nil {
		log.Println("failed to delete cache:", err)
	}

	return updatedUser, nil
}

func (r *customerRepository) Delete(id int) error {
	// return r.db.Delete(&models.Customer{}, id).Error
	if err := r.db.Delete(&models.Customer{}, id).Error; err != nil {
		return err
	}

	// Hapus cache Redis
	if err := r.redis.Del(context.Background(), "customers:all").Err(); err != nil {
		log.Println("failed to delete cache:", err)
	}

	return nil
}
