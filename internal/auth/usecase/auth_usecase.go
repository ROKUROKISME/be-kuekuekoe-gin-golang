package usecase

import (
	"be-kuekuekoe/internal/auth/repository"
	"be-kuekuekoe/pkg/helper"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type AuthUsecase interface {
	Authenticate(username, password string) (string, error)
	Logout(username string) error
}

type authUsecase struct {
	repo  repository.AuthRepository
	redis *redis.Client
}

func NewAuthUsecase(repo repository.AuthRepository, redis *redis.Client) AuthUsecase {
	return &authUsecase{
		repo:  repo,
		redis: redis,
	}
}

func (uc *authUsecase) Authenticate(username, password string) (string, error) {
	user, err := uc.repo.FindByUsername(username)
	if err != nil {
		return "", errors.New("Invalid username or password")
	}

	if !helper.CheckPasswordHash(password, user.Password) {
		return "", errors.New("Invalid username or password")
	}

	// Buat token, id, user, role
	token, err := helper.GenerateJWT(uint(user.ID), user.Username, string(user.Role))
	if err != nil {
		return "", errors.New("failed to generate token")
	}

	// 🔹 Simpan ke Redis
	// fmt.Println("Proses simpan token ke redis")
	cacheKey := fmt.Sprintf("auth:%s", username)
	expiration := 24 * time.Hour

	err = uc.redis.Set(context.Background(), cacheKey, token, expiration).Err()
	if err != nil {
		fmt.Println("❌ Gagal menyimpan token ke Redis:", err)
		return "", errors.New("failed to cache login token")
	}
	return token, nil
}

func (u *authUsecase) Logout(username string) error {
	return u.repo.Logout(username)
}
