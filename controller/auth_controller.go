package controller

import (
	"Golang_CRUD/helper"
	"Golang_CRUD/model"
	"Golang_CRUD/service"
	"errors"
	"log"
	"net/http"

	"Golang_CRUD/middleware"
)

// AuthController menangani semua request yang berhubungan dengan login dan akun.
type AuthController struct {
	authService *service.AuthService
}

// NewAuthController membuat controller dengan service yang diberikan.
func NewAuthController(authService *service.AuthService) *AuthController {
	return &AuthController{authService: authService}
}

// Register menangani POST /auth/register.
func (c *AuthController) Register(w http.ResponseWriter, r *http.Request) {
	// 1. Baca dan cek data dari user.
	var request model.RegisterRequest
	if err := readRequest(r, &request); err != nil {
		handleError(w, r, err)
		return
	}

	// 2. Simpan user baru lewat service.
	user, err := c.authService.Register(request)
	if err != nil {
		handleError(w, r, err)
		return
	}

	helper.WriteJSON(w, http.StatusCreated, "Register success", user)
}

// writeToken mengirim JWT. Dipakai oleh Login dan GoogleLogin
// agar bentuk balasannya selalu sama.
func writeToken(w http.ResponseWriter, token string) {
	helper.WriteJSON(w, http.StatusOK, "login successful", map[string]string{
		"token": token,
	})
}

// Login menangani POST /auth/login.
func (c *AuthController) Login(w http.ResponseWriter, r *http.Request) {
	// 1. Baca dan cek data dari user.
	var request model.LoginRequest
	if err := readRequest(r, &request); err != nil {
		handleError(w, r, err)
		return
	}

	// 2. Cek email dan password lewat service, lalu dapatkan JWT.
	token, err := c.authService.Login(request)
	if err != nil {
		handleError(w, r, err)
		return
	}

	writeToken(w, token)
}

// GoogleLogin menangani POST /auth/google.
func (c *AuthController) GoogleLogin(w http.ResponseWriter, r *http.Request) {
	// 1. Baca dan cek data dari user.
	var request model.GoogleLoginRequest
	if err := readRequest(r, &request); err != nil {
		handleError(w, r, err)
		return
	}

	// 2. Cek keaslian token ke Google.
	// Penyebab detailnya hanya ditulis di log, tidak dikirim ke user.
	googleUser, err := helper.VerifyGoogleToken(r.Context(), request.IDToken)
	if err != nil {
		log.Println("Google token verification failed:", err)
		handleError(w, r, errInvalidGoogleToken)
		return
	}

	// 3. Cari, hubungkan, atau buat user, lalu dapatkan JWT.
	token, err := c.authService.LoginWithGoogle(googleUser)
	if err != nil {
		handleError(w, r, err)
		return
	}

	writeToken(w, token)
}

// Me menangani GET /auth/me, yaitu menampilkan data user yang sedang login.
func (c *AuthController) Me(w http.ResponseWriter, r *http.Request) {
	// ID user diambil dari token oleh middleware, bukan dikirim oleh user.
	userID := middleware.UserID(r.Context())

	user, err := c.authService.GetProfile(userID)
	if errors.Is(err, service.ErrUserNotFound) {
		helper.WriteJSON(w, http.StatusNotFound, err.Error(), nil)
		return
	}
	if err != nil {
		log.Println("Get profile failed:", err)
		helper.WriteJSON(w, http.StatusInternalServerError, "internal server error", nil)
		return
	}

	helper.WriteJSON(w, http.StatusOK, "Profile retrieved successfully", user)
}
