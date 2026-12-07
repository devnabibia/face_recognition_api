package httpapi

import (
	"errors"
	"net/http"
)

var (
	errInvalidVisionUpload = errors.New("invalid upload")
	errVisionUploadTooLarge = errors.New("upload too large")
	errUnsupportedVisionImage = errors.New("unsupported image")
)

func writeVisionUploadError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errVisionUploadTooLarge):
		fail(w, 413, "image exceeds the 10 MB limit")
	case errors.Is(err, errUnsupportedVisionImage):
		fail(w, 415, "unsupported image type; upload a JPG, PNG or WebP file")
	case errors.Is(err, errInvalidVisionUpload):
		fail(w, 400, "upload one image using multipart form field 'file'")
	default:
		fail(w, 400, "could not read uploaded image")
	}
}
