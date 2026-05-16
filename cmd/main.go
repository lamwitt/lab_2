package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"books-api/internal/config"
	"books-api/internal/controller"
	"books-api/internal/database"
	"books-api/internal/repository"
	"books-api/internal/service"
	"books-api/migrations"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := database.RunMigrations(cfg, migrations.FS); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Repositories
	bookRepo := repository.NewBookRepository(db)
	authorRepo := repository.NewAuthorRepository(db)
	publisherRepo := repository.NewPublisherRepository(db)
	genreRepo := repository.NewGenreRepository(db)

	// Services
	bookSvc := service.NewBookService(bookRepo, genreRepo)
	authorSvc := service.NewAuthorService(authorRepo)
	publisherSvc := service.NewPublisherService(publisherRepo)
	genreSvc := service.NewGenreService(genreRepo)

	// Controllers
	bookCtrl := controller.NewBookController(bookSvc)
	authorCtrl := controller.NewAuthorController(authorSvc)
	publisherCtrl := controller.NewPublisherController(publisherSvc)
	genreCtrl := controller.NewGenreController(genreSvc)

	r := gin.Default()
	bookCtrl.RegisterRoutes(r)
	authorCtrl.RegisterRoutes(r)
	publisherCtrl.RegisterRoutes(r)
	genreCtrl.RegisterRoutes(r)

	log.Printf("Server starting on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
