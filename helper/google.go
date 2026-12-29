package helper

import (
	"context"
	"errors"
	"os"
	"strings"

	"google.golang.org/api/idtoken"
)

// GoogleUser berisi data user yang kita ambil dari token Google.
type GoogleUser struct {
	ID           string // ID unik akun Google, tidak pernah berubah
	Email        string
	Name         string
	EmailTrusted bool // true jika Google menjamin email ini milik user tersebut
}

// VerifyGoogleToken memastikan token benar-benar dibuat oleh Google
// untuk aplikasi kita, lalu mengambil data user di dalamnya.
func VerifyGoogleToken(ctx context.Context, token string) (*GoogleUser, error) {
	// Validate mengecek tiga hal:
	// 1. tanda tangan token (asli dari Google atau palsu)
	// 2. token dibuat untuk Client ID kita, bukan untuk aplikasi lain
	// 3. token belum kedaluwarsa
	payload, err := idtoken.Validate(ctx, token, os.Getenv("GOOGLE_CLIENT_ID"))
	if err != nil {
		return nil, err
	}

	// Pastikan penerbit token memang Google.
	if payload.Issuer != "accounts.google.com" && payload.Issuer != "https://accounts.google.com" {
		return nil, errors.New("Token is not from Google")
	}

	// Claims adalah data tambahan di dalam token.
	// Tanda ", _" berarti: jika datanya tidak ada, pakai nilai kosong.
	email, _ := payload.Claims["email"].(string)
	name, _ := payload.Claims["name"].(string)
	emailVerified, _ := payload.Claims["email_verified"].(bool)
	workspaceDomain, _ := payload.Claims["hd"].(string)

	if payload.Subject == "" || email == "" || !emailVerified {
		return nil, errors.New("Google account data is not complete or the email is not verified")
	}

	// Samakan dengan register: email selalu disimpan dalam huruf kecil.
	email = strings.ToLower(email)

	// Jika Google tidak mengirim nama, pakai email sebagai gantinya.
	if name == "" {
		name = email
	}

	return &GoogleUser{
		ID:    payload.Subject,
		Email: email,
		Name:  name,
		// Google hanya menjamin pemilik email untuk Gmail
		// dan akun kantor/sekolah (Google Workspace).
		EmailTrusted: strings.HasSuffix(email, "@gmail.com") || workspaceDomain != "",
	}, nil
}
