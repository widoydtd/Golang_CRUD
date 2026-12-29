package controller

import (
	"encoding/json"
	"net/http"
)

// requestError adalah error karena data yang dikirim user salah.
// handleError akan membalasnya dengan status 400.
type requestError struct {
	message string
}

// Error membuat requestError bisa dipakai sebagai error biasa di Go.
func (e requestError) Error() string {
	return e.message
}

// validator adalah semua struct yang punya fungsi Validate(),
// misalnya RegisterRequest dan ProductRequest.
type validator interface {
	Validate() error
}

// readRequest membaca JSON dari body ke dalam request, lalu mengecek isinya.
// Parameter request harus berupa pointer (memakai tanda &) agar bisa diisi.
func readRequest(r *http.Request, request validator) error {
	if err := json.NewDecoder(r.Body).Decode(request); err != nil {
		return requestError{"Invalid JSON format"}
	}
	if err := request.Validate(); err != nil {
		return requestError{err.Error()}
	}

	return nil
}
