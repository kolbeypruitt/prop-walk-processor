package processor

import (
	"bytes"
	"image"

	"github.com/chai2010/webp"
	"github.com/disintegration/imaging"
)

// generateThumbnail resizes the image to the given width (maintaining aspect ratio)
// and encodes as WebP.
func generateThumbnail(img image.Image, width, quality int) ([]byte, error) {
	thumb := imaging.Resize(img, width, 0, imaging.Lanczos)

	var buf bytes.Buffer
	if err := webp.Encode(&buf, thumb, &webp.Options{Quality: float32(quality)}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
