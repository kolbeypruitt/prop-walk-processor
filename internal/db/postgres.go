package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PhotoJob struct {
	ID          string
	PropertyID  string
	StoragePath string
	RoomKey     string
}

type ProcessedResult struct {
	WebPPath      string
	ThumbnailPath string
	CapturedAt    *time.Time
	CameraMake    string
	CameraModel   string
	GPSLat        *float64
	GPSLng        *float64
	ImageWidth    int
	ImageHeight   int
	FileSize      int64
	ProcessedSize int64
}

type DB struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, databaseURL string) (*DB, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return &DB{pool: pool}, nil
}

func (d *DB) Close() {
	d.pool.Close()
}

// FetchPending returns up to `limit` photos with processing_status = 'pending'.
func (d *DB) FetchPending(ctx context.Context, limit int) ([]PhotoJob, error) {
	rows, err := d.pool.Query(ctx, `
		UPDATE photos
		SET processing_status = 'processing'
		WHERE id IN (
			SELECT id FROM photos
			WHERE processing_status = 'pending'
			ORDER BY created_at ASC
			LIMIT $1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING id, property_id, storage_path, room_key
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("fetch pending photos: %w", err)
	}
	defer rows.Close()

	var jobs []PhotoJob
	for rows.Next() {
		var j PhotoJob
		if err := rows.Scan(&j.ID, &j.PropertyID, &j.StoragePath, &j.RoomKey); err != nil {
			return nil, fmt.Errorf("scan photo row: %w", err)
		}
		jobs = append(jobs, j)
	}
	return jobs, rows.Err()
}

// UpdateProcessed writes the processing results back to the photos row.
func (d *DB) UpdateProcessed(ctx context.Context, photoID string, r *ProcessedResult) error {
	_, err := d.pool.Exec(ctx, `
		UPDATE photos SET
			processing_status = 'completed',
			webp_storage_path = @webpPath,
			thumbnail_storage_path = @thumbPath,
			captured_at = @capturedAt,
			camera_make = @cameraMake,
			camera_model = @cameraModel,
			gps_lat = @gpsLat,
			gps_lng = @gpsLng,
			image_width = @imageWidth,
			image_height = @imageHeight,
			file_size_bytes = @fileSize,
			processed_size_bytes = @processedSize
		WHERE id = @id
	`, pgx.NamedArgs{
		"id":            photoID,
		"webpPath":      r.WebPPath,
		"thumbPath":     r.ThumbnailPath,
		"capturedAt":    r.CapturedAt,
		"cameraMake":    r.CameraMake,
		"cameraModel":   r.CameraModel,
		"gpsLat":        r.GPSLat,
		"gpsLng":        r.GPSLng,
		"imageWidth":    r.ImageWidth,
		"imageHeight":   r.ImageHeight,
		"fileSize":      r.FileSize,
		"processedSize": r.ProcessedSize,
	})
	if err != nil {
		return fmt.Errorf("update processed photo %s: %w", photoID, err)
	}
	return nil
}

// UpdateStatus sets the processing_status for a photo.
func (d *DB) UpdateStatus(ctx context.Context, photoID string, status string) error {
	_, err := d.pool.Exec(ctx,
		`UPDATE photos SET processing_status = $1 WHERE id = $2`,
		status, photoID,
	)
	return err
}
