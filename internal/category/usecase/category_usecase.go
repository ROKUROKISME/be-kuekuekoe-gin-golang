package usecase

import (
	"be-kuekuekoe/internal/category/dto"
	"be-kuekuekoe/internal/category/entity"
	"be-kuekuekoe/internal/category/repository"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

type CategoryUsecase interface {
	GetAll() ([]entity.Category, error)
	GetByID(id int) (*entity.Category, error)
	GetByName(string string) ([]entity.Category, error)
	Create(req dto.CreateCategoryRequest) (*entity.Category, error)
	Update(id int, req dto.UpdateCategoryRequest) (*entity.Category, error)
	Delete(id int) error
}

type categoryUsecase struct {
	repo     repository.CategoryRepository
	Log      *logrus.Logger
	Validate *validator.Validate
	redis    *redis.Client
}

func NewCategoryUsecase(repo repository.CategoryRepository, logger *logrus.Logger, redis *redis.Client, validate *validator.Validate) CategoryUsecase {
	return &categoryUsecase{
		repo:     repo,
		Log:      logger,
		Validate: validate,
		redis:    redis,
	}
}

func (u *categoryUsecase) GetAll() ([]entity.Category, error) {
	categories, err := u.repo.GetAll()
	if err != nil {
		u.Log.Warnf("Invalid request body : %+v", err)
		return nil, err
	}
	return categories, nil
}

func (u *categoryUsecase) GetByName(name string) ([]entity.Category, error) {
	return u.repo.GetByName(name)
}

func (u *categoryUsecase) GetByID(id int) (*entity.Category, error) {
	return u.repo.GetByID(id)
}

func (u *categoryUsecase) Create(req dto.CreateCategoryRequest) (*entity.Category, error) {

	// ✅ validasi DTO, bukan entity
	if err := u.Validate.Struct(req); err != nil {
		validationErrors := dto.ParseValidationErrors(err)
		// bungkus jadi error JSON
		b, _ := json.Marshal(validationErrors)
		return nil, errors.New(string(b))
	}

	// mapping DTO → entity
	category := entity.Category{
		Name: req.Name,
	}

	existing, err := u.repo.GetByCategoryname(category.Name)
	if existing != nil {
		u.Log.Warnf("Invalid request categoryname : %+v", err)
		return nil, errors.New("categoryname sudah digunakan")
	}

	return u.repo.Create(&category)
}

func (u *categoryUsecase) Update(id int, req dto.UpdateCategoryRequest) (*entity.Category, error) {

	if err := u.Validate.Struct(req); err != nil {
		validationErrors := dto.ParseValidationErrors(err)
		b, _ := json.Marshal(validationErrors)
		return nil, errors.New(string(b))
	}

	category := entity.Category{
		Name: req.Name,
	}

	return u.repo.Update(id, &category)
}

func (u *categoryUsecase) Delete(id int) error {

	_, err := u.repo.GetByID(id)
	if err != nil {
		u.Log.Warnf("Invalid category : %+v", err)
		return fmt.Errorf("tidak terdapat category dengan ID = %d", id)
	}
	return u.repo.Delete(id)
}
