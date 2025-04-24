package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/spectrumwebco/django-go/src/admin"
	"github.com/spectrumwebco/django-go/src/auth"
	"github.com/spectrumwebco/django-go/src/core/app"
	"github.com/spectrumwebco/django-go/src/core/models"
	"github.com/spectrumwebco/django-go/src/core/settings"
	"github.com/spectrumwebco/django-go/src/db"
)

type User struct {
	models.Model
	Username  string `json:"username" form:"username" binding:"required"`
	Email     string `json:"email" form:"email" binding:"required,email"`
	FirstName string `json:"first_name" form:"first_name"`
	LastName  string `json:"last_name" form:"last_name"`
	IsActive  bool   `json:"is_active" form:"is_active"`
	IsStaff   bool   `json:"is_staff" form:"is_staff"`
}

type Product struct {
	models.Model
	Name        string  `json:"name" form:"name" binding:"required"`
	Description string  `json:"description" form:"description"`
	Price       float64 `json:"price" form:"price" binding:"required"`
	Stock       int     `json:"stock" form:"stock"`
	IsAvailable bool    `json:"is_available" form:"is_available"`
}

type Order struct {
	models.Model
	UserID    uint    `json:"user_id" form:"user_id" binding:"required"`
	ProductID uint    `json:"product_id" form:"product_id" binding:"required"`
	Quantity  int     `json:"quantity" form:"quantity" binding:"required"`
	Total     float64 `json:"total" form:"total"`
	Status    string  `json:"status" form:"status"`
}

func main() {
	config := settings.NewSettings()
	config.Set("DEBUG", true)
	config.Set("SECRET_KEY", "django-go-admin-example-secret-key")
	config.Set("ALLOWED_HOSTS", []string{"localhost", "127.0.0.1"})
	config.Set("DATABASE_URL", "sqlite://django-go-admin.db")
	config.Set("STATIC_URL", "/static/")
	
	dir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	
	staticRoot := filepath.Join(dir, "..", "..", "src", "admin", "frontend", "dist")
	config.Set("STATIC_ROOT", staticRoot)

	application := app.NewApplication(config)
	
	database, err := db.NewDatabase(config)
	if err != nil {
		log.Fatal(err)
	}
	
	database.RegisterModel(&User{})
	database.RegisterModel(&Product{})
	database.RegisterModel(&Order{})
	
	err = database.CreateTables()
	if err != nil {
		log.Fatal(err)
	}
	
	adminSite := admin.NewSite("admin", "Django-Go Admin Example")
	adminSite.DB = database
	
	userAdmin := &admin.ModelAdmin{
		ListDisplay:    []string{"ID", "Username", "Email", "FirstName", "LastName", "IsActive", "IsStaff"},
		ListFilter:     []string{"IsActive", "IsStaff"},
		SearchFields:   []string{"Username", "Email", "FirstName", "LastName"},
		Ordering:       []string{"Username"},
		ListPerPage:    20,
		ReadOnlyFields: []string{"ID"},
	}
	
	productAdmin := &admin.ModelAdmin{
		ListDisplay:    []string{"ID", "Name", "Price", "Stock", "IsAvailable"},
		ListFilter:     []string{"IsAvailable"},
		SearchFields:   []string{"Name", "Description"},
		Ordering:       []string{"Name"},
		ListPerPage:    20,
		ReadOnlyFields: []string{"ID"},
	}
	
	orderAdmin := &admin.ModelAdmin{
		ListDisplay:    []string{"ID", "UserID", "ProductID", "Quantity", "Total", "Status"},
		ListFilter:     []string{"Status"},
		SearchFields:   []string{"UserID", "ProductID"},
		Ordering:       []string{"-ID"},
		ListPerPage:    20,
		ReadOnlyFields: []string{"ID"},
	}
	
	adminSite.Register(&User{}, userAdmin)
	adminSite.Register(&Product{}, productAdmin)
	adminSite.Register(&Order{}, orderAdmin)
	
	application.RegisterAdmin(adminSite)
	
	user := &User{
		Username:  "admin",
		Email:     "admin@example.com",
		FirstName: "Admin",
		LastName:  "User",
		IsActive:  true,
		IsStaff:   true,
	}
	
	database.Create(user)
	
	products := []Product{
		{
			Name:        "Product 1",
			Description: "This is product 1",
			Price:       19.99,
			Stock:       100,
			IsAvailable: true,
		},
		{
			Name:        "Product 2",
			Description: "This is product 2",
			Price:       29.99,
			Stock:       50,
			IsAvailable: true,
		},
		{
			Name:        "Product 3",
			Description: "This is product 3",
			Price:       39.99,
			Stock:       25,
			IsAvailable: false,
		},
	}
	
	for _, product := range products {
		database.Create(&product)
	}
	
	orders := []Order{
		{
			UserID:    1,
			ProductID: 1,
			Quantity:  2,
			Total:     39.98,
			Status:    "completed",
		},
		{
			UserID:    1,
			ProductID: 2,
			Quantity:  1,
			Total:     29.99,
			Status:    "pending",
		},
	}
	
	for _, order := range orders {
		database.Create(&order)
	}
	
	log.Println("Starting Django-Go Admin Example server at http://localhost:8000/admin/")
	log.Println("Username: admin")
	log.Println("Email: admin@example.com")
	
	err = http.ListenAndServe(":8000", application.Handler())
	if err != nil {
		log.Fatal(err)
	}
}
