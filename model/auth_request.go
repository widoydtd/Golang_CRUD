package model

import (
	"errors"
	"net/mail"
	"strings"
)

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r *RegisterRequest) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))

	if r.Name == "" || len(r.Name) > 100 {
		return errors.New("Name must be filled. 100 characters max.")
	}

	address, err := mail.ParseAddress(r.Email)
	if err != nil || address.Address != r.Email || len(r.Email) > 255 {
		return errors.New("Invalid email format")
	}

	if len(r.Password) < 8 || len(r.Password) > 72 {
		return errors.New("Password must be 8-72 characters long")
	}

	return nil
}

func (r *LoginRequest) Validate() error {
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))

	if r.Email == "" || r.Password == "" {
		return errors.New("Email and password must be filled")
	}

	return nil
}

// GoogleLoginRequest adalah data yang dikirim saat login dengan Google.
type GoogleLoginRequest struct {
	IDToken string `json:"id_token"`
}

// Validate memastikan token tidak kosong.
// Keaslian token dicek terpisah di helper/google.go.
func (r *GoogleLoginRequest) Validate() error {
	if r.IDToken == "" {
		return errors.New("id_token needs to be filled")
	}

	return nil
}
