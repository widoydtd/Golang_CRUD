package repository

import (
	"strings"

	"Golang_CRUD/model"

	"gorm.io/gorm"
)

// ProductRepository adalah daftar kemampuan yang harus dimiliki
// oleh repository product.
type ProductRepository interface {
	Create(product *model.Product) error
	Update(product *model.Product) error
	Delete(id uint) error
	FindByID(id uint) (*model.Product, error)
	FindAll(query model.ProductQuery) ([]model.Product, int64, error)
}

// productRepository adalah implementasi yang memakai database asli.
type productRepo struct {
	db *gorm.DB
}

// NewProductRepository membuat repository dengan koneksi database yang diberikan.
func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepo{db: db}
}

// Create menyimpan product baru. ID dan waktu dibuat diisi otomatis.
func (r *productRepo) Create(product *model.Product) error {
	return r.db.Create(product).Error
}

// Update menyimpan semua kolom product yang sudah ada.
func (r *productRepo) Update(product *model.Product) error {
	return r.db.Save(product).Error
}

// Delete menghapus product berdasarkan ID.
func (r *productRepo) Delete(id uint) error {
	result := r.db.Where("id = ?", id).Delete(&model.Product{})
	if result.Error != nil {
		return result.Error
	}

	// Menghapus data yang tidak ada TIDAK dianggap error oleh database.
	// Karena itu, kita cek sendiri jumlah baris yang terhapus.
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

// FindByID mencari product berdasarkan ID.
// Jika tidak ada, hasilnya error gorm.ErrRecordNotFound.
func (r *productRepo) FindByID(id uint) (*model.Product, error) {
	var product model.Product
	err := r.db.Where("id = ?", id).First(&product).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// likeEscaper membuat karakter khusus LIKE dianggap sebagai teks biasa.
// Di dalam LIKE, tanda % berarti "teks apa pun" dan _ berarti "satu huruf apa pun".
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// FindAll mengambil product untuk satu halaman,
// sekaligus menghitung jumlah semua product yang cocok.
func (r *productRepo) FindAll(query model.ProductQuery) ([]model.Product, int64, error) {
	// Dimulai dengan slice kosong supaya hasilnya [] di JSON, bukan null.
	products := []model.Product{}
	var total int64

	// 1. Siapkan query ke tabel products. Pada tahap ini belum dijalankan.
	db := r.db.Model(&model.Product{})

	// 2. Jika user mengisi search, tambahkan syarat pencarian nama.
	// ILIKE mencocokkan teks tanpa membedakan huruf besar dan kecil.
	// Tanda % di awal dan akhir berarti kata boleh berada di posisi mana pun.
	if query.Search != "" {
		db = db.Where("name ILIKE ?", "%"+likeEscaper.Replace(query.Search)+"%")
	}

	// 3. Tambahkan syarat filter yang diisi user.
	// Setiap Where digabung dengan AND, jadi product harus memenuhi semuanya.
	if query.Category != "" {
		// LOWER mengubah kedua sisi menjadi huruf kecil,
		// agar "elektronik" cocok dengan "Elektronik"
		db = db.Where("LOWER(category) = LOWER(?)", query.Category)
	}
	if query.MinPrice > 0 {
		db = db.Where("price >= ?", query.MinPrice)
	}
	if query.MaxPrice > 0 {
		db = db.Where("Price <= ?", query.MaxPrice)
	}

	// 4. Hitung jumlah product yang cocok, untuk mengetahui jumlah halaman.
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 5. Ambil product yang cocok untuk halaman yang diminta saja.
	err := db.
		Order("id DESC").       // product terbaru tampil lebih dulu
		Limit(query.Limit).     // ambil paling banyak sejumlah limit
		Offset(query.Offset()). //lewati product milik halaman sebelumnya
		Find(&products).Error
	if err != nil {
		return nil, 0, err
	}

	return products, total, nil
}
