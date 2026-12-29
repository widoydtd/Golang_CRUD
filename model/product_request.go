package model

import (
	"errors"
	"strings"
)

// ProductRequest adalah data yang dikirim user
// saat membuat (create) atau mengubah (update) product.
type ProductRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Price       int64  `json:"price"`
}

// Validate merapikan data, lalu memastikan isinya sesuai aturan.
func (r *ProductRequest) Validate() error {
	// Buang spasi berlebih di awal dan akhir teks.
	r.Name = strings.TrimSpace(r.Name)
	r.Description = strings.TrimSpace(r.Description)
	r.Category = strings.TrimSpace(r.Category)

	// Batas 200 dan 100 mengikuti ukuran kolom di model/product.go.
	if r.Name == "" || len(r.Name) > 200 {
		return errors.New("name is required, maximum 200 characters")
	}
	if r.Category == "" || len(r.Category) > 100 {
		return errors.New("category is required, maximum 100 characters")
	}

	// Jika price tidak dikirim, nilainya otomatis 0, sehingga ikut ditolak di sini.
	if r.Price <= 0 {
		return errors.New("price must be greater than 0")
	}

	return nil
}
