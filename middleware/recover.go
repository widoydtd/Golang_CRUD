package middleware

import (
	"Golang_CRUD/helper"
	"log"
	"net/http"
	"runtime/debug"
)

// Recover menangkap panic, yaitu error tak terduga yang mengentikan handler.
// Tanpa ini, koneksi langsung terputus dan user tidak menerima balasan apa pun.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// defer menjalankan fungsi ini paling akhir, termasuk saat terjadi panic.
		defer func() {
			// recover mengambil isi panic. Hasilnya nil jika tidak ada panic.
			if err := recover(); err != nil {
				// debug.Stack menunjukkan file dan baris penyebab panic.
				log.Printf("panic: %v\n%s", err, debug.Stack())
				helper.WriteJSON(w, http.StatusInternalServerError, "internal server error", nil)
			}
		}()

		// Jalankan handler asli.
		next.ServeHTTP(w, r)
	})
}
