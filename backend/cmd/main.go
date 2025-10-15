package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"manggalakec/internal/config"
	"manggalakec/internal/delivery/http"
	"manggalakec/internal/entity"
	"manggalakec/internal/repository"
	"manggalakec/internal/usecase"
	"manggalakec/pkg/storage"
)

func main() {
	// Load konfigurasi dari .env
	cfg := config.Load()

	// Koneksi ke database PostgreSQL
	db, err := gorm.Open(postgres.Open(cfg.DBDSN), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal konek ke database:", err)
	}

	// Auto-migrate tabel
	if err := db.AutoMigrate(
		&entity.Profile{}, &entity.Activity{}, &entity.Document{}, &entity.User{}, &entity.ActivityPhoto{},
	); err != nil {
		log.Fatal("Gagal migrasi:", err)
	}

	// Koneksi ke MinIO
	store, err := storage.New(cfg.MinioEndpoint, cfg.MinioAccess, cfg.MinioSecret, cfg.MinioBucket, cfg.MinioUseSSL)
	if err != nil {
		log.Fatal("Gagal konek ke MinIO:", err)
	}

	// Inisialisasi repository, usecase, dan handler
	repo := repository.New(db)
	uc := usecase.New(repo)
	h := http.NewHandler(uc, store, cfg.JWTSecret, cfg.MaxUploadMB)

	// Inisialisasi Fiber
	app := fiber.New()

	// Middleware CORS agar frontend bisa akses
	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSOrigins,
		AllowCredentials: true,
		AllowHeaders:     "Content-Type, Authorization",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
	}))

	// Setup routing
	http.SetupRoutes(app, h, cfg.JWTSecret)

	// Jalankan server
	log.Printf("Backend berjalan di port %s", cfg.AppPort)
	log.Fatal(app.Listen(":" + cfg.AppPort))
}
