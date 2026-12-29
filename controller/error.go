package controller

import (
	"Golang_CRUD/helper"
	"Golang_CRUD/service"
	"errors"
	"log"
	"net/http"
)

// errInvalidGoogleToken muncul jika token Google gagal diverifikasi.
var errInvalidGoogleToken = errors.New("invalid Google token")

// handleError adalah satu-satunya tempat yang mengubah error menjadi response.
// Jika nanti ada jenis error baru, cukup tambahkan di sini.
func handleError(w http.ResponseWriter, r *http.Request, err error) {
	// errors.As mengecek apakah err berjenis requestError.
	var badRequest requestError

	// Tentukan status code berdasarkan jenis error.
	var status int
	switch {
	case errors.As(err, &badRequest):
		status = http.StatusBadRequest // 400: data dari user salah

	case errors.Is(err, service.ErrInvalidLogin), errors.Is(err, errInvalidGoogleToken):
		status = http.StatusUnauthorized // 401: gagal login

	case errors.Is(err, service.ErrUserNotFound), errors.Is(err, service.ErrProductNotFound):
		status = http.StatusNotFound // 404: data tidak ada
	case errors.Is(err, service.ErrEmailTaken), errors.Is(err, service.ErrCannotLink):
		status = http.StatusConflict // 409: bentrok dengan data yang sudah ada

	default:
		// Error yang tidak dikenal, misalnya database mati.
		// Detailnya hanya ditulis di log agar tidak bocor ke user.
		log.Printf("%s %s failed: %v", r.Method, r.URL.Path, err)
		helper.WriteJSON(w, http.StatusInternalServerError, "internal server error", nil)
		return
	}

	helper.WriteJSON(w, status, err.Error(), nil)
}
