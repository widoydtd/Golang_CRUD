package helper

import (
	"encoding/json"
	"net/http"
)

// Response adalah bentuk semua balasan dari API kita.
// omitempty berarti: jika kosong, field itu tidak ditampilkan.
type Response struct {
	Success    bool        `json:"success"`
	Message    string      `json:"message"`
	Data       any         `json:"data,omitempty"`
	Pagination *Pagination `json:"pagination,omitempty"`
}

// Pagination berisi keterangan halaman pada response berbentuk daftar.
type Pagination struct {
	Page       int   `json:"page"`        // halaman yang sedang dilihat
	Limit      int   `json:"limit"`       // jumlah data per halaman
	TotalItems int64 `json:"total_items"` // jumlah semua data
	TotalPages int64 `json:"total_pages"` // jumlah semua halaman
}

// writeResponse menulis header, status code, dan JSON.
// Huruf awalnya kecil karena hanya dipakai di dalam package helper.
func writeResponse(w http.ResponseWriter, status int, response Response) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(response)
}

// WriteList mengirim response berbentuk daftar, lengkap dengan pagination.
func WriteList(w http.ResponseWriter, message string, data any, page, limit int, totalItems int64) {
	// Bagi total data dengan limit, lalu bulatkan ke atas.
	// Contoh: 11 data dengan limit 5 menjadi (11 + 5 - 1) / 5 = 3 halaman.
	totalPages := (totalItems + int64(limit) - 1) / int64(limit)

	writeResponse(w, http.StatusOK, Response{
		Success: true,
		Message: message,
		Data:    data,
		Pagination: &Pagination{
			Page:       page,
			Limit:      limit,
			TotalItems: totalItems,
			TotalPages: totalPages,
		},
	})
}

// WriteJSON mengirim response biasa.
func WriteJSON(w http.ResponseWriter, status int, message string, data any) {
	writeResponse(w, status, Response{
		// Status di bawah 400 berarti berhasil, 400 ke atas berarti gagal.
		Success: status < 400,
		Message: message,
		Data:    data,
	})
}
