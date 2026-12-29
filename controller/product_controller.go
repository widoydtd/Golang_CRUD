package controller

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"Golang_CRUD/helper"
	"Golang_CRUD/model"
	"Golang_CRUD/service"
)

// ProductController menangani semua request yang berhubungan dengan product.
type ProductController struct {
	productService *service.ProductService
}

// NewProductController membuat controller dengan service yang diberikan.
func NewProductController(productService *service.ProductService) *ProductController {
	return &ProductController{productService: productService}
}

// productID mengambil ID dari URL, misalnya 5 dari /products/5.
// Huruf awalnya kecil karena hanya dipakai di package controller.
func productID(r *http.Request) (uint, error) {
	// PathValue("id") mengambil bagian {id} yang ditulis di route (main.go).
	// Hasilnya berupa teks, jadi perlu diubah menjadi angka.
	// Angka 63 membatasi nilainya sesuai kapasitas kolom ID di Postgres.
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 63)
	if err != nil {
		return 0, requestError{"invalid product ID"}
	}
	return uint(id), err
}

// Create menangani POST /products.
func (c *ProductController) Create(w http.ResponseWriter, r *http.Request) {
	// 1. Baca JSON dari body request, lalu cek isinya.
	var request model.ProductRequest
	if err := readRequest(r, &request); err != nil {
		handleError(w, r, err)
		return
	}

	// 2. Simpan product lewat service.
	product, err := c.productService.Create(request)
	if err != nil {
		handleError(w, r, err)
		return
	}

	// 3. Status 201 berarti data baru berhasil dibuat.
	helper.WriteJSON(w, http.StatusCreated, "product created successfully", product)
}

// Update menangani PUT /products/{id}.
func (c *ProductController) Update(w http.ResponseWriter, r *http.Request) {
	// 1. Ambil ID dari URL.
	id, err := productID(r)
	if err != nil {
		handleError(w, r, err)
		return
	}

	// 2. Baca dan cek data dari user.
	var request model.ProductRequest
	if err := readRequest(r, &request); err != nil {
		handleError(w, r, err)
		return
	}

	// 3. Ubah product lewat service.
	product, err := c.productService.Update(id, request)
	if err != nil {
		handleError(w, r, err)
		return
	}

	helper.WriteJSON(w, http.StatusOK, "product updated successfully", product)
}

// Delete menangani DELETE /products/{id}.
func (c *ProductController) Delete(w http.ResponseWriter, r *http.Request) {
	// 1. Ambil ID dari URL. Delete tidak membutuhkan body.
	id, err := productID(r)
	if err != nil {
		handleError(w, r, err)
		return
	}

	// 2. Hapus product lewat service.
	if err := c.productService.Delete(id); err != nil {
		handleError(w, r, err)
		return
	}

	// Data sudah tidak ada, jadi cukup kirim pesan.
	helper.WriteJSON(w, http.StatusOK, "product deleted successfully", nil)
}

func (c *ProductController) GetByID(w http.ResponseWriter, r *http.Request) {
	// 1. Ambil ID dari URL. Request GET tidak membutuhkan body.
	id, err := productID(r)
	if err != nil {
		handleError(w, r, err)
		return
	}

	// 2. Ambil product lewat service.
	product, err := c.productService.GetByID(id)
	if err != nil {
		handleError(w, r, err)
		return
	}

	// 3. Kirim data product ke user.
	helper.WriteJSON(w, http.StatusOK, "product retrieved successfully", product)

}

// maxPriceFilter adalah batas angka untuk filter harga, yaitu 1 triliun.
// Tanda _ hanya pemisah agar angka mudah dibaca
const maxPriceFilter = 1_000_000_000_000

// queryInt mengambil angka dari URL, misalnya 2 dari ?page=2.
// Jika tidak diisi, hasilnya defaultValue.
// Jika diisi, nilainya harus angka dari 1 sampai max.
func queryInt(r *http.Request, name string, defaultValue, min, max int) (int, error) {
	text := r.URL.Query().Get(name)
	if text == "" {
		return defaultValue, nil
	}

	// Atoi mengubah teks menjadi angka.
	value, err := strconv.Atoi(text)
	if err != nil || value < min || value > max {
		return 0, requestError{fmt.Sprintf("%s must be a number between %d and %d", name, min, max)}
	}

	return value, nil
}

// parseProductQuery mengumpulkan semua pilihan user dari URL.
// Jika ada satu saja yang tidak valid, hasilnya error.
func parseProductQuery(r *http.Request) (model.ProductQuery, error) {
	// TrimSpace membuang spasi berlebih di awal dan akhir teks.
	query := model.ProductQuery{
		Search:   strings.TrimSpace(r.URL.Query().Get("search")),
		Category: strings.TrimSpace(r.URL.Query().Get("category")),
	}
	var err error

	// Jika page dan limit tidak diisi: halaman 1, dengan 10 product per halaman.
	if query.Page, err = queryInt(r, "page", 1, 1, 1_000_000); err != nil {
		return query, err
	}
	// Limit dibatasi 100 supaya user tidak bisa meminta semua data sekaligus.
	if query.Limit, err = queryInt(r, "limit", 10, 1, 100); err != nil {
		return query, err
	}

	// Jika harga tidak diisi, nilainya 0, yang berarti tidak dibatasi.
	if query.MinPrice, err = queryInt(r, "min_price", 0, 0, maxPriceFilter); err != nil {
		return query, err
	}
	if query.MaxPrice, err = queryInt(r, "max_price", 0, 1, maxPriceFilter); err != nil {
		return query, err
	}

	// Harga terendah tidak boleh melebihi harga tertinggi.
	if query.MaxPrice > 0 && query.MinPrice > query.MaxPrice {
		return query, requestError{"min_price must not be greater than max_price"}
	}

	return query, nil
}

// GetList menangani GET /products.
func (c *ProductController) GetList(w http.ResponseWriter, r *http.Request) {
	// 1. Ambil semua pilihan user dari URL.
	query, err := parseProductQuery(r)
	if err != nil {
		handleError(w, r, err)
		return
	}

	// 2. Ambil daftar product lewat service.
	products, total, err := c.productService.GetList(query)
	if err != nil {
		handleError(w, r, err)
		return
	}

	// 3. Kirim daftar product beserta keterangan halamannya.
	helper.WriteList(w, "product retrieved successfully", products, query.Page, query.Limit, total)
}
