package usecase

import (
	"be-kuekuekoe/internal/user/dto"
	"be-kuekuekoe/internal/user/entity"
	"be-kuekuekoe/internal/user/repository"
	"be-kuekuekoe/pkg/helper"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

type UserUsecase interface {
	GetAll() ([]entity.User, error)
	GetByID(id int) (*entity.User, error)
	GetByName(string string) ([]entity.User, error)
	Create(req dto.CreateUserRequest) (*entity.User, error)
	Update(id int, req dto.UpdateUserRequest) (*entity.User, error)
	Delete(id int) error
}

type userUsecase struct {
	repo     repository.UserRepository
	Log      *logrus.Logger
	Validate *validator.Validate
	redis    *redis.Client
}

func NewUserUsecase(repo repository.UserRepository, logger *logrus.Logger, redis *redis.Client, validate *validator.Validate) UserUsecase {
	return &userUsecase{
		repo:     repo,
		Log:      logger,
		Validate: validate,
		redis:    redis,
	}
}

func (u *userUsecase) GetAll() ([]entity.User, error) {
	users, err := u.repo.GetAll()
	if err != nil {
		u.Log.Warnf("Invalid request body : %+v", err)
		return nil, err
	}
	return users, nil
}

func (u *userUsecase) GetByName(name string) ([]entity.User, error) {
	return u.repo.GetByName(name)
}

func (u *userUsecase) GetByID(id int) (*entity.User, error) {
	return u.repo.GetByID(id)
}

func (u *userUsecase) Create(req dto.CreateUserRequest) (*entity.User, error) {

	// ✅ validasi DTO, bukan entity
	if err := u.Validate.Struct(req); err != nil {
		validationErrors := dto.ParseValidationErrors(err)
		// bungkus jadi error JSON
		b, _ := json.Marshal(validationErrors)
		return nil, errors.New(string(b))
	}

	// mapping DTO → entity
	user := entity.User{
		Username: req.Username,
		Name:     req.Name,
		JK:       req.JK,
		Password: req.Password,
		Role:     req.Role,
	}

	existing, err := u.repo.GetByUsername(user.Username)
	if existing != nil {
		u.Log.Warnf("Invalid request username : %+v", err)
		return nil, errors.New("username sudah digunakan")
	}

	hashed, err := helper.HashPassword(user.Password)
	if err != nil {
		u.Log.Warnf("Invalid hash password : %+v", err)
		return nil, errors.New("gagal hash password")
	}
	user.Password = hashed
	return u.repo.Create(&user)
}

func (u *userUsecase) Update(id int, req dto.UpdateUserRequest) (*entity.User, error) {

	if err := u.Validate.Struct(req); err != nil {
		fmt.Println(err)
		validationErrors := dto.ParseValidationErrors(err)
		b, _ := json.Marshal(validationErrors)
		return nil, errors.New(string(b))
	}

	user := entity.User{
		Username: req.Username,
		Name:     req.Name,
		JK:       req.JK,
		Role:     req.Role,
		Password: req.Password,
	}

	hashed, err := helper.HashPassword(user.Password)
	if err != nil {
		return nil, errors.New("gagal hash password")
	}
	user.Password = hashed
	return u.repo.Update(id, &user)
}

func (u *userUsecase) Delete(id int) error {

	_, err := u.repo.GetByID(id)
	if err != nil {
		u.Log.Warnf("Invalid user : %+v", err)
		return fmt.Errorf("tidak terdapat user dengan ID = %d", id)
	}
	return u.repo.Delete(id)
}
