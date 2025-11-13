package usecase

import (
	"be-kuekuekoe/internal/cake/dto"
	"be-kuekuekoe/internal/cake/entity"
	"be-kuekuekoe/internal/cake/mapper"
	"be-kuekuekoe/internal/cake/repository"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"

	"github.com/go-playground/validator/v10"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

type CakeUsecase interface {
	GetAll() ([]dto.CakeResponse, error)
	GetByID(id int) (*dto.CakeResponse, error)
	GetByName(string string) ([]dto.CakeResponse, error)
	Create(req dto.CreateCakeRequest, file *multipart.FileHeader) (*dto.CakeResponse, error)
	Update(id int, req dto.UpdateCakeRequest, file *multipart.FileHeader) (*dto.CakeResponse, error)
	Delete(id int) error
}

type cakeUsecase struct {
	repo     repository.CakeRepository
	Log      *logrus.Logger
	Validate *validator.Validate
	redis    *redis.Client
}

func NewCakeUsecase(repo repository.CakeRepository, logger *logrus.Logger, redis *redis.Client, validate *validator.Validate) CakeUsecase {
	return &cakeUsecase{
		repo:     repo,
		Log:      logger,
		Validate: validate,
		redis:    redis,
	}
}

// func (u *cakeUsecase) GetAll() ([]entity.Cake, error) {
func (u *cakeUsecase) GetAll() ([]dto.CakeResponse, error) {
	cakes, err := u.repo.GetAll()
	if err != nil {
		u.Log.Warnf("Invalid request body : %+v", err)
		return nil, err
	}

	return mapper.ToCakesResponses(cakes), nil
	// return cakes, nil
}

func (u *cakeUsecase) GetByName(name string) ([]dto.CakeResponse, error) {
	cakes, err := u.repo.GetByName(name)
	if err != nil {
		u.Log.Warnf("Invalid request body : %+v", err)
		return nil, err
	}

	return mapper.ToCakesResponses(cakes), nil
}

func (u *cakeUsecase) GetByID(id int) (*dto.CakeResponse, error) {
	// return u.repo.GetByID(id)
	cake, err := u.repo.GetByID(id)
	if err != nil {
		u.Log.Warnf("Invalid request body : %+v", err)
		return nil, err
	}

	return mapper.ToCakeResponses(cake), nil
}

func (u *cakeUsecase) Create(req dto.CreateCakeRequest, file *multipart.FileHeader) (*dto.CakeResponse, error) {

	// ✅ validasi DTO, bukan entity
	if err := u.Validate.Struct(req); err != nil {
		validationErrors := dto.ParseValidationErrors(err)
		// bungkus jadi error JSON
		b, _ := json.Marshal(validationErrors)
		return nil, errors.New(string(b))
	}

	// ✅ Cek duplikasi nama cake
	existing, err := u.repo.GetByCakeName(req.Name)
	if err != nil {
		u.Log.Errorf("Gagal cek duplikasi cake: %+v", err)
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("Name sudah digunakan")
	}

	// 🔹 Proses upload file jika ada
	var imagePath string
	if file != nil {
		imagePath, err = u.repo.SaveFile(file)
		if err != nil {
			u.Log.Errorf("Gagal upload gambar: %+v", err)
			return nil, errors.New("gagal menyimpan file gambar")
		}
	}

	// mapping DTO → entity
	cake := entity.Cake{
		CategoryID: req.CategoryID,
		Name:       req.Name,
		Price:      int(req.Price),
		Stock:      int16(req.Stock),
		Image:      imagePath,
	}
	created, err := u.repo.Create(&cake)
	if err != nil {
		u.Log.Errorf("Gagal update cake: %+v", err)
		return nil, err
	}

	return mapper.ToCakeResponses(created), nil
}

func (u *cakeUsecase) Update(id int, req dto.UpdateCakeRequest, file *multipart.FileHeader) (*dto.CakeResponse, error) {

	// ✅ validasi DTO, bukan entity
	if err := u.Validate.Struct(req); err != nil {
		validationErrors := dto.ParseValidationErrors(err)
		// bungkus jadi error JSON
		b, _ := json.Marshal(validationErrors)
		return nil, errors.New(string(b))
	}
	// ✅ 2. Ambil data lama agar Image tidak hilang
	existingCake, err := u.repo.GetByID(id)

	if err != nil {
		u.Log.Errorf("Gagal menemukan cake: %+v", err)
		return nil, errors.New("Cake tidak ditemukan")
	}

	// // ✅ Cek duplikasi nama cake
	// existing, err := u.repo.GetByCakeName(req.Name)
	// if err != nil {
	// 	u.Log.Errorf("Gagal cek duplikasi cake: %+v", err)
	// 	return nil, err
	// }
	// if existing != nil {
	// 	return nil, errors.New("Name sudah digunakan")
	// }

	// 🔹 Proses upload file jika ada
	var imagePath string

	if file != nil {
		imagePath, err = u.repo.SaveFile(file)
		if err != nil {
			u.Log.Errorf("Gagal upload gambar: %+v", err)
			return nil, errors.New("gagal menyimpan file gambar")
		}
	}

	// ✅ 5. Update field
	existingCake.CategoryID = req.CategoryID
	existingCake.Name = req.Name
	existingCake.Price = int(req.Price)
	existingCake.Stock = int16(req.Stock)

	// ⚠️ Hanya update gambar kalau user kirim file baru
	if imagePath != "" {
		existingCake.Image = imagePath
	}

	// ✅ 6. Simpan perubahan
	updated, err := u.repo.Update(id, existingCake)
	if err != nil {
		u.Log.Errorf("Gagal update cake: %+v", err)
		return nil, err
	}

	return mapper.ToCakeResponses(updated), nil
}

func (u *cakeUsecase) Delete(id int) error {

	_, err := u.repo.GetByID(id)
	if err != nil {
		u.Log.Warnf("Invalid cake : %+v", err)
		return fmt.Errorf("tidak terdapat cake dengan ID = %d", id)
	}
	return u.repo.Delete(id)
}
