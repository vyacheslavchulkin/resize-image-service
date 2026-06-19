package service

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"

	"github.com/davidbyttow/govips/v2/vips"
	"github.com/dgraph-io/ristretto/v2"
	errs "github.com/vyacheslavchulkin/resize-image-service/internal/errors"
	"github.com/vyacheslavchulkin/resize-image-service/internal/model"
)

type FileStoreInterface interface {
	GetFullPath() string
	FileExists(relativePath string) bool
}

type ResizeService struct {
	cache     *ristretto.Cache[string, *model.Image]
	fileStore FileStoreInterface
}

func NewResizeService(cache *ristretto.Cache[string, *model.Image], fileStore FileStoreInterface) *ResizeService {
	return &ResizeService{cache, fileStore}
}

func (r *ResizeService) ByHeight(ctx context.Context, originalPath string, h int) (*model.Image, error) {
	return r.resize(ctx, originalPath, -1, h)
}

func (r *ResizeService) ByWidth(ctx context.Context, originalPath string, w int) (*model.Image, error) {
	return r.resize(ctx, originalPath, w, -1)
}

func (r *ResizeService) ByWidthAndHeight(ctx context.Context, originalPath string, h int, w int) (*model.Image, error) {
	return r.resize(ctx, originalPath, w, h)
}

func calculateScale(w, h, orig_w, orig_h int) float64 {
	if w <= 0 && h <= 0 {
		return 1
	} else if w > 0 && h <= 0 {
		return float64(w) / float64(orig_w)
	} else if h > 0 && w <= 0 {
		return float64(h) / float64(orig_h)
	}

	scaleX := float64(w) / float64(orig_w)
	scaleY := float64(h) / float64(orig_h)
	return min(scaleX, scaleY)
}

func generateCacheKey(path string, w int, h int) string {
	return fmt.Sprintf("%s|%d|%d", sha256.Sum256([]byte(path)), w, h)
}

func generateETag(path string, width int, height int, modTime int64) string {
	// Use metadata instead of full data hash for better performance
	data := fmt.Sprintf("%s|%d|%d|%d", path, width, height, modTime)
	hash := sha256.Sum256([]byte(data))
	return fmt.Sprintf("\"%x\"", hash[:8])
}

func (r *ResizeService) resize(ctx context.Context, originalPath string, width int, height int) (*model.Image, error) {
	// Validate dimensions
	if (width < 0 && width != -1) || (height < 0 && height != -1) {
		return nil, fmt.Errorf("invalid dimensions: width=%d, height=%d", width, height)
	}

	if (width == 0 || width == -1) && (height == 0 || height == -1) {
		return nil, fmt.Errorf("at least one dimension must be specified")
	}

	// Check if file exists before processing
	if !r.fileStore.FileExists(originalPath) {
		return nil, errs.ErrFileNotFound
	}

	key := generateCacheKey(originalPath, width, height)

	if img, found := r.cache.Get(key); found {
		return img, nil
	}

	// Check context cancellation before expensive operations
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	fullPath := filepath.Join(r.fileStore.GetFullPath(), originalPath)

	img, err := vips.NewImageFromFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("cannot load image %q: %w", originalPath, err)
	}
	defer img.Close()

	scale := calculateScale(width, height, img.Width(), img.Height())

	if scale <= 0 {
		return nil, fmt.Errorf("invalid scale calculated")
	}

	// Check context again before resize
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	if err := img.Resize(scale, vips.KernelLanczos3); err != nil {
		return nil, fmt.Errorf("resize failed: %w", err)
	}

	exportParams := &vips.JpegExportParams{
		Quality:        85,
		StripMetadata:  true,
		OptimizeCoding: true,
	}

	data, _, err := img.ExportJpeg(exportParams)
	if err != nil {
		return nil, fmt.Errorf("export failed: %w", err)
	}

	// Get file modification time for ETag
	info, err := os.Stat(fullPath)
	var modTime int64
	if err == nil {
		modTime = info.ModTime().Unix()
	}

	resizedImg := &model.Image{
		Data:        data,
		ContentType: "image/jpeg",
		Size:        int64(len(data)),
		ETag:        generateETag(originalPath, width, height, modTime),
	}

	r.saveCache(key, resizedImg)

	return resizedImg, nil
}

func (r *ResizeService) saveCache(key string, img *model.Image) {
	r.cache.Set(key, img, img.Size)
}
