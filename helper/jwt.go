package helper

import (
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// GenerateToken membuat JWT baru untuk user yang berhasil login.
func GenerateToken(userID uint) (string, error) {
	now := time.Now()

	// Claims adalah isi token.
	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatUint(uint64(userID), 10),      // ID user dalam bentuk teks
		IssuedAt:  jwt.NewNumericDate(now),                     // waktu dibuat
		ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour)), // berlaku 24 jam
	}

	// Tanda tangani token dengan JWT_SECRET supaya tidak bisa dipalsukan.
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}

// ParseToken memeriksa keaslian JWT, lalu mengembalikan ID user di dalamnya.
func ParseToken(tokenString string) (uint, error) {
	var claims jwt.RegisteredClaims

	// ParseWithClaims mengecek tanda tangan dan masa berlaku,
	// lalu mengisi variabel claims dengan isi token.
	_, err := jwt.ParseWithClaims(
		tokenString,
		&claims,
		// Fungsi ini memberi tahu library kunci yang dipakai untuk mengecek.
		func(token *jwt.Token) (any, error) {
			return []byte(os.Getenv("JWT_SECRET")), nil
		},
		// Hanya terima metode yang sama dengan saat token dibuat.
		jwt.WithValidMethods([]string{"HS256"}),
		// Tolak token yang tidak punya waktu kedaluwarsa.
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return 0, err
	}

	// Ubah ID user dari teks kembali menjadi angka.
	userID, err := strconv.ParseUint(claims.Subject, 10, 64)
	if err != nil {
		return 0, errors.New("invalid user ID in token")
	}

	return uint(userID), nil
}
