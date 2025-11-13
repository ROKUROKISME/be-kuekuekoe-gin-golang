package usecase

import (
	"be-kuekuekoe/internal/customer/dto"
	"be-kuekuekoe/internal/customer/entity"
	"be-kuekuekoe/internal/customer/repository"
	"be-kuekuekoe/pkg/helper"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

type CustomerUsecase interface {
	GetAll() ([]entity.Customer, error)
	GetByID(id int) (*entity.Customer, error)
	GetByName(string string) ([]entity.Customer, error)
	Create(req dto.CreateCustomerRequest) (*entity.Customer, error)
	Update(id int, req dto.UpdateCustomerRequest) (*entity.Customer, error)
	Delete(id int) error
}

type customerUsecase struct {
	repo     repository.CustomerRepository
	Log      *logrus.Logger
	Validate *validator.Validate
	redis    *redis.Client
}

func NewUserUsecase(repo repository.CustomerRepository, logger *logrus.Logger, redis *redis.Client, validate *validator.Validate) CustomerUsecase {
	return &customerUsecase{
		repo:     repo,
		Log:      logger,
		Validate: validate,
		redis:    redis,
	}
}

func (u *customerUsecase) GetAll() ([]entity.Customer, error) {
	customers, err := u.repo.GetAll()
	if err != nil {
		u.Log.Warnf("Invalid request body : %+v", err)
		return nil, err
	}
	return customers, nil
}

func (u *customerUsecase) GetByName(name string) ([]entity.Customer, error) {
	return u.repo.GetByName(name)
}

func (u *customerUsecase) GetByID(id int) (*entity.Customer, error) {
	return u.repo.GetByID(id)
}

func (u *customerUsecase) Create(req dto.CreateCustomerRequest) (*entity.Customer, error) {

	// ✅ validasi DTO, bukan entity
	if err := u.Validate.Struct(req); err != nil {
		validationErrors := dto.ParseValidationErrors(err)
		// bungkus jadi error JSON
		b, _ := json.Marshal(validationErrors)
		return nil, errors.New(string(b))
	}

	// mapping DTO → entity
	customer := entity.Customer{
		Username: req.Username,
		Name:     req.Name,
		JK:       req.JK,
		Password: req.Password,
	}

	existing, err := u.repo.GetByUsername(customer.Username)
	if existing != nil {
		u.Log.Warnf("Invalid request username : %+v", err)
		return nil, errors.New("username sudah digunakan")
	}

	hashed, err := helper.HashPassword(customer.Password)
	if err != nil {
		u.Log.Warnf("Invalid hash password : %+v", err)
		return nil, errors.New("gagal hash password")
	}
	customer.Password = hashed
	return u.repo.Create(&customer)
}

func (u *customerUsecase) Update(id int, req dto.UpdateCustomerRequest) (*entity.Customer, error) {

	if err := u.Validate.Struct(req); err != nil {
		fmt.Println(err)
		validationErrors := dto.ParseValidationErrors(err)
		b, _ := json.Marshal(validationErrors)
		return nil, errors.New(string(b))
	}

	customer := entity.Customer{
		Username: req.Username,
		Name:     req.Name,
		JK:       req.JK,
		Password: req.Password,
	}

	hashed, err := helper.HashPassword(customer.Password)
	if err != nil {
		return nil, errors.New("gagal hash password")
	}
	customer.Password = hashed
	return u.repo.Update(id, &customer)
}

func (u *customerUsecase) Delete(id int) error {

	_, err := u.repo.GetByID(id)
	if err != nil {
		u.Log.Warnf("Invalid customer : %+v", err)
		return fmt.Errorf("tidak terdapat customer dengan ID = %d", id)
	}
	return u.repo.Delete(id)
}
