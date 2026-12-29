package service

import (
	"Golang_CRUD/helper"
	"Golang_CRUD/model"
	"Golang_CRUD/repository"
	"errors"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrEmailTaken   = errors.New("Email is already taken")
	ErrInvalidLogin = errors.New("Email or password is incorrect")

	// ErrCannotLink muncul jika email sudah dipakai, tetapi akun Google-nya
	// tidak aman untuk dihubungkan secara otomatis.
	ErrCannotLink = errors.New("Email has been registered. Please login")

	// ErrUserNotFound muncul jika token valid, tetapi user-nya sudah dihapus.
	ErrUserNotFound = errors.New("user not found")
)

type AuthService struct {
	userRepo repository.UserRepository
}

func NewAuthService(userRepo repository.UserRepository) *AuthService {
	return &AuthService{userRepo: userRepo}
}

func (s *AuthService) Register(request model.RegisterRequest) (*model.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	password := string(hash)

	user := &model.User{
		Name:     request.Name,
		Email:    request.Email,
		Password: &password,
	}

	err = s.userRepo.Create(user)
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return nil, ErrEmailTaken
	}
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *AuthService) Login(request model.LoginRequest) (string, error) {
	user, err := s.userRepo.FindByEmail(request.Email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", ErrInvalidLogin
	}
	if err != nil {
		return "", err
	}

	if user.Password == nil {
		return "", ErrInvalidLogin
	}

	err = bcrypt.CompareHashAndPassword([]byte(*user.Password), []byte(request.Password))
	if err != nil {
		return "", ErrInvalidLogin
	}

	return helper.GenerateToken(user.ID)
}

// LoginWithGoogle menerima data user yang tokennya SUDAH diverifikasi,
// lalu mengembalikan JWT milik aplikasi kita.
func (s *AuthService) LoginWithGoogle(googleUser *helper.GoogleUser) (string, error) {
	// Kasus 1: akun Google ini sudah pernah login, jadi langsung buat JWT.
	user, err := s.userRepo.FindByGoogleID(googleUser.ID)
	if err == nil {
		return helper.GenerateToken(user.ID)
	}
	// Error selain "data not found" berarti ada masalah di database.
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return "", err
	}

	// Kasus 2: belum pernah login Google, tetapi email-nya sudah terdaftar.
	user, err = s.userRepo.FindByEmail(googleUser.Email)
	if err == nil {
		// Tolak jika email tidak dijamin Google,
		// atau user ini sudah terhubung ke akun Google lain.
		if !googleUser.EmailTrusted || user.GoogleID != nil {
			return "", ErrCannotLink
		}

		// Hubungkan (link) akun Google ke user yang sudah ada.
		user.GoogleID = &googleUser.ID
		if err := s.userRepo.Update(user); err != nil {
			return "", err
		}
		return helper.GenerateToken(user.ID)
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return "", err
	}

	// Kasus 3: user benar-benar baru, jadi buat akun tanpa password.
	user = &model.User{
		Name:     googleUser.Name,
		Email:    googleUser.Email,
		GoogleID: &googleUser.ID,
	}
	if err := s.userRepo.Create(user); err != nil {
		return "", err
	}

	return helper.GenerateToken(user.ID)
}

// GetProfile mengambil data user yang sedang login.
func (s *AuthService) GetProfile(userID uint) (*model.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}

	return user, nil
}
