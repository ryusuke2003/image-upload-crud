package handler

import (
	"net/http"

	"example.com/image-crud/backend/internal/model"
	"example.com/image-crud/backend/repository"
	"github.com/labstack/echo/v4"
)

type ImageHandler struct {
	repo *repository.ImageRepository
}

func NewImageHandler(repo *repository.ImageRepository) *ImageHandler {
	return &ImageHandler{repo: repo}
}

type PostImageRequest struct {
	OriginalName string `json: "original_name`
	ContentType  string `json: "content_type`
	FileSize     int64  `json: "file_size`
}

func (h *ImageHandler) PostImage(c echo.Context) error {
	var req PostImageRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
	}
	if req.OriginalName == "" || req.ContentType == "" || req.FileSize <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "missing or invalid fields",
		})
	}
	image := &model.Image{
		OriginalName: req.OriginalName,
		ContentType:  req.ContentType,
		FileSize:     req.FileSize,
	}

	if err := h.repo.Create(image); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to create image",
		})
	}

	return c.JSON(http.StatusCreated, image)
}

func (h *ImageHandler) GetAllImages(c echo.Context) error {
	var images []model.Image
	if err := h.repo.FindAll(&images); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to find images",
		})
	}
	return c.JSON(http.StatusOK, images)
}

