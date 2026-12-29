package service

import (
	"errors"

	"Golang_CRUD/model"
	"Golang_CRUD/repository"

	"gorm.io/gorm"
)

// ErrProductNotFound muncul jika product dengan ID tersebut tidak ada.
var ErrProductNotFound = errors.New("product not found")

// ProductService berisi aturan bisnis untuk product.
type ProductService struct {
	productRepository repository.ProductRepository
}

// NewProductService membuat service dengan repository yang diberikan.
func NewProductService(productRepository repository.ProductRepository) *ProductService {
	return &ProductService{productRepository: productRepository}
}

// Create membuat product baru dari data yang dikirim user.
func (s *ProductService) Create(request model.ProductRequest) (*model.Product, error) {
	// Pindahkan data dari request ke model yang mewakili tabel products.
	product := &model.Product{
		Name:        request.Name,
		Description: request.Description,
		Category:    request.Category,
		Price:       request.Price,
	}

	if err := s.productRepository.Create(product); err != nil {
		return nil, err
	}

	// Setelah disimpan, product.ID sudah terisi oleh database.
	return product, nil
}

// Update mengganti isi product yang sudah ada.
func (s *ProductService) Update(id uint, request model.ProductRequest) (*model.Product, error) {
	// 1. Ambil dulu data lamanya, sekaligus memastikan product memang ada.
	product, err := s.productRepository.FindByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrProductNotFound
	}
	if err != nil {
		return nil, err
	}

	// 2. Timpa dengan data baru. ID dan CreatedAt tidak disentuh.
	product.Name = request.Name
	product.Description = request.Description
	product.Category = request.Category
	product.Price = request.Price

	// 3. Simpan. UpdatedAt diperbarui otomatis oleh GORM.
	if err := s.productRepository.Update(product); err != nil {
		return nil, err
	}

	return product, nil
}

// Delete menghapus product berdasarkan ID.
func (s *ProductService) Delete(id uint) error {
	err := s.productRepository.Delete(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrProductNotFound
	}

	// Jika berhasil, err bernilai nil.
	return err
}

// GetByID mengambil satu product berdasarkan ID.
func (s *ProductService) GetByID(id uint) (*model.Product, error) {
	product, err := s.productRepository.FindByID(id)

	// Ubah error milik GORM menjadi error milik aplikasi kita,
	// agar controller tidak perlu mengenal GORM.
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrProductNotFound
	}
	if err != nil {
		return nil, err
	}

	return product, nil
}

// GetList mengambil daftar product untuk satu halaman,
// beserta jumlah semua product.
func (s *ProductService) GetList(query model.ProductQuery) ([]model.Product, int64, error) {
	return s.productRepository.FindAll(query)
}
