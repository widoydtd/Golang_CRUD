package repository

import (
	"Golang_CRUD/model"

	"gorm.io/gorm"
)

// UserRepository adalah daftar kemampuan yang harus dimiliki
// oleh repository user. Service hanya mengenal interface ini.
type UserRepository interface {
	Create(user *model.User) error
	Update(user *model.User) error
	FindByID(id uint) (*model.User, error)
	FindByEmail(email string) (*model.User, error)
	FindByGoogleID(googleID string) (*model.User, error)
}

// userRepository adalah implementasi yang memakai database asli.
type userRepo struct {
	db *gorm.DB
}

// NewUserRepository membuat repository dengan koneksi database yang diberikan.
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepo{db: db}
}

// Create menyimpan user baru. ID diisi otomatis oleh database.
func (r *userRepo) Create(user *model.User) error {
	return r.db.Create(user).Error
}

// Update menyimpan perubahan pada user yang sudah ada.
func (r *userRepo) Update(user *model.User) error {
	return r.db.Save(user).Error
}

// FindByID mencari user berdasarkan ID.
// Jika tidak ada, hasilnya error gorm.ErrRecordNotFound.
func (r *userRepo) FindByID(id uint) (*model.User, error) {
	var user model.User
	err := r.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByEmail mencari user berdasarkan email.
// Jika tidak ada, hasilnya error gorm.ErrRecordNotFound.
func (r *userRepo) FindByEmail(email string) (*model.User, error) {
	var user model.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByGoogleID mencari user berdasarkan ID akun Google.
// Jika tidak ada, hasilnya error gorm.ErrRecordNotFound.
func (r *userRepo) FindByGoogleID(googleID string) (*model.User, error) {
	var user model.User
	err := r.db.Where("google_id = ?", googleID).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
