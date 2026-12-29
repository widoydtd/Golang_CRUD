package service

import (
	"Golang_CRUD/model"
	"errors"
	"testing"

	"gorm.io/gorm"
)

// fakeProductRepository adalah repository tiruan yang menyimpan product di memori.
type fakeProductRepository struct {
	// Map dengan ID sebagai kunci, supaya product mudah dicari dan dihapus.
	products map[uint]*model.Product
	lastID   uint
}

func (f *fakeProductRepository) Create(product *model.Product) error {
	// Tiru database yang mengisi ID secara otomatis.
	f.lastID++
	product.ID = f.lastID
	f.products[product.ID] = product
	return nil
}

func (f *fakeProductRepository) Update(product *model.Product) error {
	f.products[product.ID] = product
	return nil
}

func (f *fakeProductRepository) Delete(id uint) error {
	if _, found := f.products[id]; !found {
		return gorm.ErrRecordNotFound
	}
	delete(f.products, id)
	return nil
}

func (f *fakeProductRepository) FindByID(id uint) (*model.Product, error) {
	product, found := f.products[id]
	if !found {
		return nil, gorm.ErrRecordNotFound
	}
	return product, nil
}

// FindAll versi tiruan mengembalikan semua product.
// Search, filter, dan pagination dikerjakan oleh database, jadi tidak dites di sini.
func (f *fakeProductRepository) FindAll(query model.ProductQuery) ([]model.Product, int64, error) {
	products := []model.Product{}
	for _, product := range f.products {
		products = append(products, *product)
	}
	return products, int64(len(products)), nil
}

// newTestProductService menyiapkan service dengan repository tiruan
// yang sudah berisi satu product dengan ID 1.
func newTestProductService(t *testing.T) *ProductService {
	t.Helper()

	service := NewProductService(&fakeProductRepository{
		products: map[uint]*model.Product{},
	})

	_, err := service.Create(model.ProductRequest{
		Name:        "Keyboard",
		Description: "Switch merah",
		Category:    "Elektronik",
		Price:       450000,
	})
	if err != nil {
		t.Fatal("failed to prepare product:", err)
	}

	return service
}

func TestProductCreate(t *testing.T) {
	service := newTestProductService(t)

	product, err := service.Create(model.ProductRequest{
		Name:        "Mouse",
		Description: "Warna hitam",
		Category:    "Elektronik",
		Price:       150000,
	})
	if err != nil {
		t.Fatal("create should succeed", err)
	}

	// Bandingkan seluruh isi product sekaligus.
	expected := model.Product{
		ID:          2, // ID 1 sudah dipakai Keyboard
		Name:        "Mouse",
		Description: "Warna hitam",
		Category:    "Elektronik",
		Price:       150000,
	}
	if *product != expected {
		t.Errorf("expected %+v, got %+v", expected, *product)
	}
}

func TestProductGetByID(t *testing.T) {
	service := newTestProductService(t)

	product, err := service.GetByID(1)
	if err != nil {
		t.Fatal("product should be found", err)
	}
	if product.Name != "Keyboard" {
		t.Errorf("expected Keyboard, got %s", product.Name)
	}
}

func TestProductGetList(t *testing.T) {
	service := newTestProductService(t)

	products, total, err := service.GetList(model.ProductQuery{Page: 1, Limit: 10})
	if err != nil {
		t.Fatal("get list should succeed:", err)
	}
	if len(products) != 1 || total != 1 {
		t.Errorf("expected 1 product, got %d with total %d", len(products), total)
	}
}

func TestProductUpdate(t *testing.T) {
	service := newTestProductService(t)

	_, err := service.Update(1, model.ProductRequest{
		Name:        "Keyboard Baru",
		Description: "Switch biru",
		Category:    "Aksesoris",
		Price:       425000,
	})
	if err != nil {
		t.Fatal("update should succeed", err)
	}

	// Ambil ulang untuk memastikan perubahan benar-benar tersimpan.
	product, err := service.GetByID(1)
	if err != nil {
		t.Fatal("product should be found:", err)
	}
	expected := model.Product{
		ID:          1, // ID tidak boleh berubah
		Name:        "Keyboard Baru",
		Description: "Switch biru",
		Category:    "Aksesoris",
		Price:       425000,
	}
	if *product != expected {
		t.Errorf("expected %+v, got %+v", expected, *product)
	}
}

func TestProductDelete(t *testing.T) {
	service := newTestProductService(t)

	if err := service.Delete(1); err != nil {
		t.Fatal("delete should succeed", err)
	}

	// Setelah dihapus, product tidak boleh ditemukan lagi.
	if _, err := service.GetByID(1); !errors.Is(err, ErrProductNotFound) {
		t.Errorf("expected ErrProductNotFound, got %v", err)
	}
}

func TestProductNotFound(t *testing.T) {
	service := newTestProductService(t)

	// ID 999 tidak ada, jadi ketiga fungsi harus memberi error yang sama.
	_, getErr := service.GetByID(999)
	_, updateErr := service.Update(999, model.ProductRequest{Name: "X"})
	deleteErr := service.Delete(999)

	for name, err := range map[string]error{
		"GetByID": getErr,
		"Update":  updateErr,
		"Delete":  deleteErr,
	} {
		if !errors.Is(err, ErrProductNotFound) {
			t.Errorf("%s: expected ErrProductNotFound, got %v", name, err)
		}
	}
}
