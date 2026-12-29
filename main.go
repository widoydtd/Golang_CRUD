package main

import (
	_ "embed" // diperlukan supaya //go:embed di bawah bisa dipakai
	"html/template"
	"log"
	"net/http"
	"os"

	"Golang_CRUD/config"
	"Golang_CRUD/controller"
	"Golang_CRUD/helper"
	"Golang_CRUD/middleware"
	"Golang_CRUD/model"
	"Golang_CRUD/repository"
	"Golang_CRUD/service"

	"github.com/joho/godotenv"
)

// Isi file HTML dimasukkan ke dalam program saat di-build,
// jadi file-nya tidak perlu disalin terpisah ke container.
//
//go:embed public/google-login.html
var googleLoginHTML string

func main() {
	// Baca file .env. Di dalam Docker file ini tidak ada, jadi error-nya diabaikan.
	_ = godotenv.Load()

	// Hentikan aplikasi sejak awal jika pengaturan penting belum diisi.
	for _, key := range []string{"JWT_SECRET", "GOOGLE_CLIENT_ID"} {
		if os.Getenv(key) == "" {
			log.Fatal(key + " is still empty on .env")
		}
	}

	// Hubungkan ke database.
	db, err := config.ConnectDatabase()
	if err != nil {
		log.Fatal("Failed connecting to database: ", err)
	}

	// Buat atau sesuaikan tabel berdasarkan struct di folder model.
	err = db.AutoMigrate(&model.User{}, &model.Product{})
	if err != nil {
		log.Fatal("Failed creating table: ", err)
	}
	log.Println("Connected to database and table is ready")

	// Sambungkan setiap lapisan: repository -> service -> controller.
	userRepository := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepository)
	authController := controller.NewAuthController(authService)
	productRepository := repository.NewProductRepository(db)
	productService := service.NewProductService(productRepository)
	productController := controller.NewProductController(productService)

	// Siapkan halaman tes login Google.
	googleLoginPage := template.Must(template.New("google-login").Parse(googleLoginHTML))

	// Daftarkan semua route.
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		helper.WriteJSON(w, http.StatusOK, "ok", nil)
	})

	// Auth
	mux.HandleFunc("POST /auth/register", authController.Register)
	mux.HandleFunc("POST /auth/login", authController.Login)
	mux.HandleFunc("POST /auth/google", authController.GoogleLogin)
	mux.HandleFunc("GET /auth/me", middleware.Auth(authController.Me))

	// Product: melihat data, tidak perlu login.
	// {id} adalah bagian URL yang nilainya berubah-ubah, misalnya /products/5.
	mux.HandleFunc("GET /products/{id}", productController.GetByID)

	// Product: mengubah data, wajib login.
	mux.HandleFunc("POST /products", middleware.Auth(productController.Create))
	mux.HandleFunc("PUT /products/{id}", middleware.Auth(productController.Update))
	mux.HandleFunc("DELETE /products/{id}", middleware.Auth(productController.Delete))

	// Halaman tes, hanya untuk mencoba login Google di laptop.
	mux.HandleFunc("GET /google-login", func(w http.ResponseWriter, r *http.Request) {
		// Header ini diminta Google saat tes di localhost tanpa HTTPS.
		w.Header().Set("Referrer-Policy", "no-referrer-when-downgrade")
		googleLoginPage.Execute(w, os.Getenv("GOOGLE_CLIENT_ID"))
	})

	mux.HandleFunc("GET /products", productController.GetList)

	// Alamat atau method yang tidak cocok dengan route mana pun di atas.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		helper.WriteJSON(w, http.StatusNotFound, "endpoint not found, check the URL and method", nil)
	})

	// mux.HandleFunc("GET /panic-test", func(w http.ResponseWriter, r *http.Request) {
	// 	panic("test")
	// })

	// Pakai port dari .env, atau 3000 jika kosong.
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "3000"
	}

	log.Println("Server is running on port " + port)
	log.Fatal(http.ListenAndServe(":"+port, middleware.Recover(mux)))
}
