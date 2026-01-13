package main

import (
	"log"

	"example.com/image-crud/backend/handler"
	"example.com/image-crud/backend/internal/db"
	"example.com/image-crud/backend/internal/model"
	"example.com/image-crud/backend/repository"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	conn, err := db.Open()
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	if err := conn.AutoMigrate(&model.Image{}); err != nil {
		log.Fatalf("failed to migrate: %v", err)
	}

	imageRepo := repository.NewImageRepository(conn)

	imageHandler := handler.NewImageHandler(imageRepo)

	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"http://localhost:5173"},
		AllowMethods: []string{"GET", "POST", "PATCH", "DELETE"},
	}))

	e.POST("/images", imageHandler.PostImage)
	e.GET("/images", imageHandler.GetAllImages)
	// e.GET("/images/:id", imageHandler.GetImage)

	e.Logger.Fatal(e.Start(":8080"))
}
