package middleware

import (
	"Golang_CRUD/helper"
	"context"
	"net/http"
	"strings"
)

// contextKey adalah tipe khusus supaya nama kunci kita
// tidak bentrok dengan kunci milik package lain.

type contextKey string

// userIDKey adalah nama kunci untuk menyimpan ID user di context.
const userIDKey contextKey = "userID"

// Auth membungkus sebuah handler supaya hanya bisa diakses
// oleh user yang mengirim JWT yang valid.
//
// Parameter next adalah handler asli yang dijalankan jika token valid.

func Auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. Ambil token dari header. Formatnya: "Authorization: Bearer <token>".
		// CutPrefix membuang kata "Bearer " dan memberi tahu apakah kata itu ada.
		token, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !found || token == "" {
			helper.WriteJSON(w, http.StatusUnauthorized, "missing access token", nil)
			return // berhenti di sini, handler asli tidak dijalankan
		}

		// 2. Periksa keaslian dan masa berlaku token.
		userID, err := helper.ParseToken(token)
		if err != nil {
			helper.WriteJSON(w, http.StatusUnauthorized, "invalid or expired token", nil)
			return
		}

		// 3. Titipkan ID user di context supaya bisa dibaca controller.
		ctx := context.WithValue(r.Context(), userIDKey, userID)

		// 4. Token valid, lanjutkan ke handler asli.
		next(w, r.WithContext(ctx))
	}
}

// UserID mengambil ID user yang dititipkan oleh Auth.
// Hanya dipakai di handler yang dibungkus Auth.
func UserID(ctx context.Context) uint {
	userID, _ := ctx.Value(userIDKey).(uint)
	return userID
}
