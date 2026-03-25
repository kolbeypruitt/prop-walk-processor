package processor

import (
	"bytes"
	"time"

	"github.com/rwcarlsen/goexif/exif"
)

type EXIFData struct {
	CapturedAt  *time.Time
	CameraMake  string
	CameraModel string
	GPSLat      *float64
	GPSLng      *float64
}

// extractEXIF parses EXIF metadata from raw image bytes.
func extractEXIF(data []byte) (*EXIFData, error) {
	x, err := exif.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	result := &EXIFData{}

	// Capture timestamp
	if t, err := x.DateTime(); err == nil {
		result.CapturedAt = &t
	}

	// Camera make
	if tag, err := x.Get(exif.Make); err == nil {
		if v, err := tag.StringVal(); err == nil {
			result.CameraMake = v
		}
	}

	// Camera model
	if tag, err := x.Get(exif.Model); err == nil {
		if v, err := tag.StringVal(); err == nil {
			result.CameraModel = v
		}
	}

	// GPS coordinates
	lat, lng, err := x.LatLong()
	if err == nil {
		result.GPSLat = &lat
		result.GPSLng = &lng
	}

	return result, nil
}
