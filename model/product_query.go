package model

// ProductQuery berisi pilihan user saat melihat daftar product.
// Nilainya diambil dari URL, misalnya /products?category=elektronik&min_price=100000.

type ProductQuery struct {
	Page     int    // halaman yang ingin dilihat, dimulai dari 1
	Limit    int    // jumlah product per halaman
	Search   string // kata yang dicari di nama product, kosong berarti semua
	Category string // kategori yang dipilih, kosong berarti semua
	MinPrice int    // harga terendah, 0 berarti tidak dibatasi
	MaxPrice int    // harga tertinggi, 0 berarti tidak dibatasi
}

// Offset menghitung berapa product yang dilewati.
// Contoh: page 3 dengan limit 5 berarti melewati (3-1) x 5 = 10 product.
func (q ProductQuery) Offset() int {
	return (q.Page - 1) * q.Limit
}
