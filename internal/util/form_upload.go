package util

import (
	"fmt"
	"mime/multipart"
	"net/http"
	"reflect"
	"strconv"

	"github.com/gin-gonic/gin"
)

func BindFormData[T any](c *gin.Context) (T, *multipart.FileHeader, error) {
	var req T
	val := reflect.ValueOf(&req).Elem()
	t := val.Type()

	// Pastikan multipart form diparsing dulu
	if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
		return req, nil, fmt.Errorf("Invalid parse multipart form: %v", err)
	}

	for i := 0; i < val.NumField(); i++ {
		field := t.Field(i)
		formKey := field.Tag.Get("form")
		if formKey == "" {
			continue
		}

		formValue := c.PostForm(formKey)
		// fmt.Printf("Key=%s Value=%s\n", formKey, formValue)

		if formValue == "" {
			continue
		}

		switch field.Type.Kind() {
		case reflect.Int, reflect.Int32:
			v, _ := strconv.Atoi(formValue)
			val.Field(i).SetInt(int64(v))
		case reflect.Float64:
			v, _ := strconv.ParseFloat(formValue, 64)
			val.Field(i).SetFloat(v)
		default:
			val.Field(i).SetString(formValue)
		}
	}

	// Ambil file image
	file, err := c.FormFile("image")
	if err != nil && err != http.ErrMissingFile {
		return req, nil, fmt.Errorf("error ambil file: %v", err)
	}

	if file != nil {
		// Isi nama file ke field Image (kalau ada)
		field := val.FieldByName("Image")
		if field.IsValid() && field.Kind() == reflect.String {
			field.SetString(file.Filename)
		}
	}

	return req, file, nil
}
