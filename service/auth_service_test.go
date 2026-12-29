package service

import (
	"Golang_CRUD/helper"
	"Golang_CRUD/model"
	"errors"
	"testing"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// fakeUserRepository adalah repository tiruan yang menyimpan user di memori.
// Karena punya semua fungsi di interface UserRepository, ia bisa dipakai
// oleh AuthService sebagai pengganti repository yang asli.
type fakeUserRepository struct {
	users []*model.User
}

func (f *fakeUserRepository) Create(user *model.User) error {
	// Tiru aturan unique pada kolom email di database.
	for _, existing := range f.users {
		if existing.Email == user.Email {
			return gorm.ErrDuplicatedKey
		}
	}

	// Tiru database yang mengisi ID secara otomatis: 1, 2, 3, dan seterusnya.
	user.ID = uint(len(f.users) + 1)
	f.users = append(f.users, user)
	return nil
}

func (f *fakeUserRepository) Update(user *model.User) error {
	// Tidak perlu melakukan apa pun, karena data di memori
	// sudah ikut berubah lewat pointer.
	return nil
}

func (f *fakeUserRepository) FindByID(id uint) (*model.User, error) {
	for _, user := range f.users {
		if user.ID == id {
			return user, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (f *fakeUserRepository) FindByEmail(email string) (*model.User, error) {
	for _, user := range f.users {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (f *fakeUserRepository) FindByGoogleID(googleID string) (*model.User, error) {
	for _, user := range f.users {
		if user.GoogleID != nil && *user.GoogleID == googleID {
			return user, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

// newTestAuthService menyiapkan service dengan repository tiruan
// yang sudah berisi satu user: budi@gmail.com.
func newTestAuthService(t *testing.T) (*AuthService, *fakeUserRepository) {
	// Helper membuat lokasi error menunjuk ke test, bukan ke fungsi ini.
	t.Helper()

	// Isi JWT_SECRET hanya selama test berjalan
	t.Setenv("JWT_SECRET", "secret-for-testing")

	repo := &fakeUserRepository{}
	service := NewAuthService(repo)

	_, err := service.Register(model.RegisterRequest{
		Name:     "Budi",
		Email:    "budi@gmail.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatal("failed to prepare user:", err)
	}

	return service, repo
}

func TestRegister_HashesPassword(t *testing.T) {
	_, repo := newTestAuthService(t)
	savedPassword := *repo.users[0].Password

	// Password asli tidak boleh tersimpan apa adanya.
	if savedPassword == "password123" {
		t.Error("password must not be stored as plain text")
	}

	// Hash yang tersimpan harus cocok dengan password asli.
	if err := bcrypt.CompareHashAndPassword([]byte(savedPassword), []byte("password123")); err != nil {
		t.Error("stored hash does not match the password")
	}
}

func TestRegister_EmailTaken(t *testing.T) {
	service, _ := newTestAuthService(t)

	_, err := service.Register(model.RegisterRequest{
		Name:     "Budi Lain",
		Email:    "budi@gmail.com",
		Password: "password67",
	})

	if !errors.Is(err, ErrEmailTaken) {
		t.Errorf("expected ErrEmailTaken, got %v", err)
	}
}

func TestLogin_Success(t *testing.T) {
	service, _ := newTestAuthService(t)

	token, err := service.Login(model.LoginRequest{
		Email:    "budi@gmail.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatal("login should succeed", err)
	}

	// Token harus valid dan berisi ID milik Budi.
	userID, err := helper.ParseToken(token)
	if err != nil {
		t.Fatal("token should be valid:", err)
	}
	if userID != 1 {
		t.Errorf("expected user ID is 1, got %d", userID)
	}
}

func TestLogin_Invalid(t *testing.T) {
	service, repo := newTestAuthService(t)

	// Tambahkan user yang mendaftar lewat Google, jadi tidak punya password.
	googleID := "google-sari"
	if err := repo.Create(&model.User{Email: "sari@gmail.com", GoogleID: &googleID}); err != nil {
		t.Fatal(err)
	}

	// Table test: beberapa kasus dengan cara pengecekan yang sama.
	tests := []struct {
		name     string
		email    string
		password string
	}{
		{"wrong password", "budi@gmail.com", "wrong-password"},
		{"unknown email", "unknown@gmail.com", "password123"},
		{"user without password", "sari@gmail.com", "password123"},
	}

	for _, test := range tests {
		// t.Run menjalankan setiap kasus sebagai test tersendiri.
		_, err := service.Login(model.LoginRequest{
			Email:    test.email,
			Password: test.password,
		})
		if !errors.Is(err, ErrInvalidLogin) {
			t.Errorf("expected ErrInvalidLogin, got %v", err)
		}
	}
}

func TestLoginWithGoogle_CreateNewUser(t *testing.T) {
	service, repo := newTestAuthService(t)
	sari := &helper.GoogleUser{ID: "google-sari", Email: "sari@gmail.com", Name: "Sari", EmailTrusted: true}

	// Login dua kali dengan akun Google yang sama.
	for range 2 {
		if _, err := service.LoginWithGoogle(sari); err != nil {
			t.Fatal("Google login should succeed", err)
		}
	}

	// Hanya boleh ada dua user: Budi dan Sari. Login kedua tidak membuat user baru.
	if len(repo.users) != 2 {
		t.Errorf("expected 2 users, got %d", len(repo.users))
	}
}

func TestLoginWithGoogle_LinkExistingUser(t *testing.T) {
	service, repo := newTestAuthService(t)

	_, err := service.LoginWithGoogle(&helper.GoogleUser{
		ID: "google-budi", Email: "budi@gmail.com", Name: "Budi", EmailTrusted: true,
	})
	if err != nil {
		t.Fatal("Google login should succeed:", err)
	}

	// Akun Google dihubungkan ke Budi yang sudah ada, bukan membuat user baru.
	if len(repo.users) != 1 {
		t.Fatalf("expected 1 user, got %d", len(repo.users))
	}
	if repo.users[0].GoogleID == nil || *repo.users[0].GoogleID != "google-budi" {
		t.Error("Google account should be linked to the existing user")
	}
}

func TestLoginWithGoogle_RejectsUntrustedEmail(t *testing.T) {
	service, repo := newTestAuthService(t)

	_, err := service.LoginWithGoogle(&helper.GoogleUser{
		ID: "google-budi", Email: "budi@gmail.com", Name: "Budi",
		EmailTrusted: false, // Google tidak menjamin pemilik email ini
	})

	if !errors.Is(err, ErrCannotLink) {
		t.Errorf("expected ErrCannotLink, got %v", err)
	}
	if repo.users[0].GoogleID != nil {
		t.Error("Google account must not be linked")
	}
}

func TestGetProfile(t *testing.T) {
	service, _ := newTestAuthService(t)

	user, err := service.GetProfile(1)
	if err != nil {
		t.Fatal("profile should be found", err)
	}
	if user.Email != "budi@gmail.com" {
		t.Errorf("expected budi@gmail.com, got %s", user.Email)
	}

	// ID 999 tidak ada.
	if _, err := service.GetProfile(999); !errors.Is(err, ErrUserNotFound) {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}
}
