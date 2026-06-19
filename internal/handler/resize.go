package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/vyacheslavchulkin/resize-image-service/internal/config"
	errs "github.com/vyacheslavchulkin/resize-image-service/internal/errors"
	"github.com/vyacheslavchulkin/resize-image-service/internal/model"
)

type ResizeServiceInterface interface {
	ByHeight(ctx context.Context, originalPath string, h int) (*model.Image, error)
	ByWidth(ctx context.Context, originalPath string, w int) (*model.Image, error)
	ByWidthAndHeight(ctx context.Context, originalPath string, h int, w int) (*model.Image, error)
}

type ResizeHandler struct {
	cfg *config.Config
	svc ResizeServiceInterface
}

func NewResizeHandler(cfg *config.Config, svc ResizeServiceInterface) *ResizeHandler {
	return &ResizeHandler{cfg, svc}
}

func (h *ResizeHandler) Get(w http.ResponseWriter, r *http.Request) {
	sizeSpec := r.PathValue("size")
	filePath := r.PathValue("file_path")

	// Validate file path to prevent directory traversal attacks
	if strings.Contains(filePath, "..") || filepath.IsAbs(filePath) {
		http.Error(w, "invalid file path", http.StatusBadRequest)
		return
	}

	var img *model.Image
	var err error

	switch {
	case sizeSpec == "thumbnail":
		img, err = h.svc.ByWidthAndHeight(r.Context(), filePath, h.cfg.Thumbnail.H, h.cfg.Thumbnail.W)

	case sizeSpec == "preview":
		img, err = h.svc.ByWidthAndHeight(r.Context(), filePath, h.cfg.Preview.H, h.cfg.Preview.W)

	case strings.HasPrefix(sizeSpec, "h"):
		height, parseErr := strconv.Atoi(strings.TrimPrefix(sizeSpec, "h"))
		if parseErr != nil || height < 1 || height > h.cfg.MaxHeight {
			http.Error(w, "invalid width parameter", http.StatusBadRequest)
			return
		}
		img, err = h.svc.ByHeight(r.Context(), filePath, height)

	case strings.HasPrefix(sizeSpec, "w"):
		width, parseErr := strconv.Atoi(strings.TrimPrefix(sizeSpec, "w"))
		if parseErr != nil || width < 1 || width > h.cfg.MaxWidth {
			http.Error(w, "invalid width parameter", http.StatusBadRequest)
			return
		}
		img, err = h.svc.ByWidth(r.Context(), filePath, width)

	case strings.Contains(sizeSpec, "x"):
		parts := strings.Split(sizeSpec, "x")
		if len(parts) != 2 {
			http.Error(w, "invalid size format", http.StatusBadRequest)
			return
		}

		width, widthErr := strconv.Atoi(parts[0])
		height, heightErr := strconv.Atoi(parts[1])

		if widthErr != nil || heightErr != nil || width < 1 || height < 1 || width > 8000 || height > 8000 {
			http.Error(w, "invalid dimensions", http.StatusBadRequest)
			return
		}

		img, err = h.svc.ByWidthAndHeight(r.Context(), filePath, height, width)

	default:
		http.NotFound(w, r)
		return
	}

	if err != nil {
		if errors.Is(err, errs.ErrFileNotFound) {
			http.NotFound(w, r)
			return
		}

		log.Printf("image processing error: %v", err)
		http.Error(w, "unable to process image", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", img.ContentType)
	w.Header().Set("Cache-Control", "public, max-age=86400, immutable")
	w.Header().Set("Content-Length", strconv.Itoa(int(img.Size)))
	w.Header().Set("ETag", img.ETag)

	if r.Header.Get("If-None-Match") == img.ETag {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	w.Write(img.Data)
}
