package repository

import (
	"be-kuekuekoe/internal/models"
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type AuthRepository interface {
	FindByUsername(username string) (*models.User, error)
	Logout(username string) error
}

type authRepository struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewAuthRepository(db *gorm.DB, redis *redis.Client) AuthRepository {
	return &authRepository{db: db, redis: redis}
}

// Cari user berdasarkan username
func (r *authRepository) FindByUsername(username string) (*models.User, error) {
	var user models.User
	if err := r.db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// Delete user dari tabel users (bukan auth)
func (r *authRepository) Logout(username string) error {

	cacheKey := fmt.Sprintf("auth:%s", username)
	// Operasi langsung ke Redis dilakukan di sini.
	err := r.redis.Del(context.Background(), cacheKey).Err()
	if err != nil {
		return fmt.Errorf("failed to delete token from Redis: %w", err)
	}
	return nil
}
