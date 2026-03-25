package processor

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/jpeg"
	"log/slog"
	"strings"
	"sync"

	"github.com/kolbeypruitt/prop-walk-processor/internal/db"
	"github.com/kolbeypruitt/prop-walk-processor/internal/storage"
)

type Pipeline struct {
	db               *db.DB
	storage          *storage.Client
	webpQuality      int
	thumbnailWidth   int
	thumbnailQuality int
}

func NewPipeline(database *db.DB, store *storage.Client, webpQuality, thumbWidth, thumbQuality int) *Pipeline {
	return &Pipeline{
		db:               database,
		storage:          store,
		webpQuality:      webpQuality,
		thumbnailWidth:   thumbWidth,
		thumbnailQuality: thumbQuality,
	}
}

// Process handles a single photo job: download, process concurrently, upload results, update DB.
func (p *Pipeline) Process(ctx context.Context, job db.PhotoJob) error {
	slog.Info("processing photo", "photo_id", job.ID, "path", job.StoragePath)

	// Download original from Supabase Storage
	original, err := p.storage.Download(job.StoragePath)
	if err != nil {
		p.db.UpdateStatus(ctx, job.ID, "failed")
		return fmt.Errorf("download %s: %w", job.StoragePath, err)
	}

	// Decode image
	img, _, err := image.Decode(bytes.NewReader(original))
	if err != nil {
		p.db.UpdateStatus(ctx, job.ID, "failed")
		return fmt.Errorf("decode %s: %w", job.StoragePath, err)
	}

	bounds := img.Bounds()
	result := &db.ProcessedResult{
		ImageWidth:  bounds.Dx(),
		ImageHeight: bounds.Dy(),
		FileSize:    int64(len(original)),
	}

	// Run processing concurrently
	var wg sync.WaitGroup
	var mu sync.Mutex
	var errs []error

	wg.Add(3)

	// WebP conversion
	go func() {
		defer wg.Done()
		webpData, err := convertToWebP(img, p.webpQuality)
		if err != nil {
			mu.Lock()
			errs = append(errs, fmt.Errorf("webp: %w", err))
			mu.Unlock()
			return
		}
		mu.Lock()
		result.ProcessedSize = int64(len(webpData))
		mu.Unlock()

		webpPath := deriveWebPPath(job.StoragePath)
		if err := p.storage.Upload(webpPath, webpData, "image/webp"); err != nil {
			mu.Lock()
			errs = append(errs, fmt.Errorf("upload webp: %w", err))
			mu.Unlock()
			return
		}
		mu.Lock()
		result.WebPPath = webpPath
		mu.Unlock()
	}()

	// Thumbnail generation
	go func() {
		defer wg.Done()
		thumbData, err := generateThumbnail(img, p.thumbnailWidth, p.thumbnailQuality)
		if err != nil {
			mu.Lock()
			errs = append(errs, fmt.Errorf("thumbnail: %w", err))
			mu.Unlock()
			return
		}

		thumbPath := deriveThumbnailPath(job.StoragePath)
		if err := p.storage.Upload(thumbPath, thumbData, "image/webp"); err != nil {
			mu.Lock()
			errs = append(errs, fmt.Errorf("upload thumbnail: %w", err))
			mu.Unlock()
			return
		}
		mu.Lock()
		result.ThumbnailPath = thumbPath
		mu.Unlock()
	}()

	// EXIF extraction (best-effort)
	go func() {
		defer wg.Done()
		meta, err := extractEXIF(original)
		if err != nil {
			slog.Warn("exif extraction failed", "photo_id", job.ID, "err", err)
			return
		}
		mu.Lock()
		result.CapturedAt = meta.CapturedAt
		result.CameraMake = meta.CameraMake
		result.CameraModel = meta.CameraModel
		result.GPSLat = meta.GPSLat
		result.GPSLng = meta.GPSLng
		mu.Unlock()
	}()

	wg.Wait()

	if len(errs) > 0 {
		// Log errors but still save partial results
		for _, e := range errs {
			slog.Error("processing error", "photo_id", job.ID, "err", e)
		}
	}

	// Update database with results
	if err := p.db.UpdateProcessed(ctx, job.ID, result); err != nil {
		return fmt.Errorf("update db: %w", err)
	}

	slog.Info("photo processed", "photo_id", job.ID,
		"webp", result.WebPPath != "",
		"thumbnail", result.ThumbnailPath != "",
		"original_bytes", result.FileSize,
		"webp_bytes", result.ProcessedSize,
	)

	return nil
}

// deriveWebPPath converts "propId/room/file.jpg" to "propId/room/file.webp"
func deriveWebPPath(original string) string {
	if idx := strings.LastIndex(original, "."); idx != -1 {
		return original[:idx] + ".webp"
	}
	return original + ".webp"
}

// deriveThumbnailPath converts "propId/room/file.jpg" to "propId/room/thumb_file.webp"
func deriveThumbnailPath(original string) string {
	lastSlash := strings.LastIndex(original, "/")
	dir := original[:lastSlash+1]
	filename := original[lastSlash+1:]

	if idx := strings.LastIndex(filename, "."); idx != -1 {
		filename = filename[:idx]
	}

	return dir + "thumb_" + filename + ".webp"
}
