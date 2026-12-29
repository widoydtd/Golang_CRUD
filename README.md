# Golang_CRUD (Mini Project Berbasis Golang)

REST API sederhana untuk mengelola product di mana login-nya dapat melalui email maupun Google.

## Daftar Fitur

- Register
- Login, baik menggunakan email maupun Google
- Autentikasi dengan JWT
- Create, read, update, dan delete product
- Daftar product dengan pagination, name search, serta filter kategori dan harga
- Test unit

## Teknologi

- Go dengan `net/http`
- PostgreSQL 17
- GORM
- Docker

## Cara Menjalankan

Prerequisite: Docker Desktop

1. Salin `.env.example` menjadi `.env`:
cp .env.example .env

2. Isi `.env`, terutama `DB_PASSWORD`, `JWT_SECRET`, dan `GOOGLE_CLIENT_ID`. Penjelasannya di bagian [Konfigurasi](#konfigurasi)

3. Jalankan aplikasi dan database:
docker compose up --build -d

4. Buka http://localhost:3000/health. Jika berhasil, balasannya:
{
    "success":true,
    "message":"ok"
}

Tabel database dibuat otomatis saat aplikasi pertama kali berjalan.

| Perintah | Fungsi |
|---|---|
| `docker compose logs app` | Melihat log aplikasi |
| `docker compose down` | Mematikan aplikasi, data tetap tersimpan |
| `docker compose down -v` | Mematikan aplikasi dan menghapus semua data |

## Konfigurasi

| Variabel | Keterangan |
|---|---|
| `APP_PORT` | Port aplikasi |
| `DB_HOST` | Alamat database. Di dalam Docker nilainya otomatis diganti menjadi `postgres` |
| `DB_PORT` | Port dari database di komputer |
| `DB_USER`, `DB_PASSWORD`, `DB_NAME` | User, password, dan nama database |
| `JWT_SECRET` | Teks acak minimal 32 karakter untuk menandatangani token |
| `GOOGLE_CLIENT_ID` | Client ID (Web application) dari Google Cloud Console |

Untuk login ke Google, tambahkan `http://localhost` dan `http://localhost:3000` ke Authorized JavaScript origins milik Client ID tersebut. Jika login Google tidak dipakai, `GOOGLE_CLIENT_ID` tetap harus diisi, tetapi nilai contohnya boleh dibiarkan.

## Daftar Endpoint

| Method | Endpoint | Wajib login | Fungsi |
|---|---|---|---|
| GET | `/health` | Tidak | Cek aplikasi berjalan |
| POST | `/auth/register` | Tidak | Daftar akun baru |
| POST | `/auth/login` | Tidak | Login dengan email |
| POST | `/auth/google` | Tidak | Login dengan Google |
| GET | `/auth/me` | Ya | Data dari user yang saat ini sedang login |
| GET | `/products` | Tidak | Daftar product |
| GET | `/products/{id}` | Tidak | Detail dari satu product |
| POST | `/products` | Ya | Membuat product |
| PUT | `/products/{id}` | Ya | Mengubah product |
| DELETE | `/products/{id}` | Ya | Menghapus product |

Endpoint yang wajib login membutuhkan header berikut (token didapat dari `/auth/login` atau `/auth/google`):
Authorization: Bearer <token>

Halaman http://localhost:3000/google-login disediakan untuk mencoba login ke Google di browser.

## Pilihan di `GET /products`

| Parameter | Fungsi | Default |
|---|---|---|
| `page` | Halaman yang ingin dilihat | 1 |
| `limit` | Jumlah product per halaman, maksimal 100 | 10 |
| `search` | Mencari sebagian nama product | - |
| `category` | Kategori (tidak case-sensitive) | - |
| `min_price` | Harga terendah | - |
| `max_price` | Harga tertinggi | - |

Semua parameter bisa digabung. Contoh:

/products?search=keyboard&category=elektronik&min_price=100000&max_price=500000&page=1&limit=5

## Response Format

Berhasil:
{
  "success": true,
  "message": "product retrieved successfully",
  "data": {}
}

Gagal:
{
  "success": false,
  "message": "product not found"
}

Daftar product juga memiliki field `pagination` yang berisi `page`, `limit`, `total_items`, dan `total_pages`.

| Status | Arti |
|---|---|
| 200 | Berhasil |
| 201 | Data baru berhasil dibuat |
| 400 | Data yang dikirim tidak valid |
| 401 | Login gagal, atau token tidak ada, salah, atau kedaluwarsa |
| 404 | Data atau endpoint tidak ditemukan |
| 409 | Email sudah terdaftar |
| 500 | Internal server error |

## Dokumentasi API (Postman)

1. Di Postman (web maupun aplikasi desktop), klik Import, lalu pilih `docs/postman_collection.json`.
2. Jalankan Register, lalu Login. Token tersimpan otomatis dan dipakai oleh request lain.
3. Jalankan request lainnya. Setiap request dilengkapi contoh response.

Jika `APP_PORT` bukan 3000, ubah variabel `base_url` di tab Variables milik collection.

## Menjalankan Test

Jalankan di terminal:
go test ./service -v

## Struktur Folder

| Folder | Isi |
|---|---|
| `config` | Koneksi database |
| `controller` | Menerima request dan mengirim response |
| `docs` | Koleksi Postman |
| `helper` | Fungsi bantu: response, JWT, dan verifikasi Google |
| `middleware` | Pengecekan token dan penangkap panic |
| `model` | Bentuk tabel dan data dari request |
| `public` | Halaman tes login ke Google |
| `repository` | Query ke database |
| `service` | Aturan bisnis beserta test-nya |

Alur request: `middleware → controller → service → repository → database`

## Limitasi

- Email tidak diverifikasi saat register.
- Semua user yang login bisa mengubah dan menghapus product apa pun.
- Tidak ada logout. Token berlaku sampai kedaluwarsa."# Golang_CRUD" 
