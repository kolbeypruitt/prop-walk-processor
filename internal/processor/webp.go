package processor

import (
	"bytes"
	"image"

	"github.com/chai2010/webp"
)

// convertToWebP encodes an image as WebP at the given quality (0-100).
func convertToWebP(img image.Image, quality int) ([]byte, error) {
	var buf bytes.Buffer
	if err := webp.Encode(&buf, img, &webp.Options{Quality: float32(quality)}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
