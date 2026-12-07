package httpapi

import (
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/devnabibia/face_recognition_api/internal/recognition"
)

type visionEvent struct {
	ID           int64     `json:"id"`
	Capability   string    `json:"capability"`
	ResultCount  int       `json:"result_count"`
	ImageWidth   int       `json:"image_width"`
	ImageHeight  int       `json:"image_height"`
	ProcessingMS int64     `json:"processing_ms"`
	CreatedAt    time.Time `json:"created_at"`
}

func readVisionUpload(w http.ResponseWriter, r *http.Request) ([]byte, string, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRecognitionImageBytes+(1<<20))
	reader, err := r.MultipartReader()
	if err != nil {
		return nil, "", err
	}
	part, err := reader.NextPart()
	if err != nil || part.FormName() != "file" || part.FileName() == "" {
		return nil, "", errInvalidVisionUpload
	}
	defer part.Close()
	imageBytes, err := io.ReadAll(io.LimitReader(part, maxRecognitionImageBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(imageBytes) == 0 {
		return nil, "", errInvalidVisionUpload
	}
	if len(imageBytes) > maxRecognitionImageBytes {
		return nil, "", errVisionUploadTooLarge
	}
	contentType := strings.Split(http.DetectContentType(imageBytes), ";")[0]
	switch contentType {
	case "image/jpeg", "image/png", "image/webp":
	default:
		return nil, "", errUnsupportedVisionImage
	}
	return imageBytes, contentType, nil
}

func (s *Server) detectObjects(w http.ResponseWriter, r *http.Request) {
	imageBytes, contentType, err := readVisionUpload(w, r)
	if err != nil {
		writeVisionUploadError(w, err)
		return
	}
	client, err := recognition.New(s.cfg.RecognitionURL)
	if err != nil {
		fail(w, 503, "vision worker is not configured")
		return
	}
	started := time.Now()
	result, err := client.DetectObjects(r.Context(), imageBytes, contentType)
	if err != nil {
		fail(w, 502, "object detection is temporarily unavailable")
		return
	}
	if err := s.recordVisionEvent(r, "object_detection", result.ObjectCount, result.ImageWidth, result.ImageHeight, time.Since(started)); err != nil {
		fail(w, 500, "could not save analysis summary")
		return
	}
	writeJSON(w, 200, result)
}

func (s *Server) extractImageText(w http.ResponseWriter, r *http.Request) {
	imageBytes, contentType, err := readVisionUpload(w, r)
	if err != nil {
		writeVisionUploadError(w, err)
		return
	}
	client, err := recognition.New(s.cfg.RecognitionURL)
	if err != nil {
		fail(w, 503, "vision worker is not configured")
		return
	}
	started := time.Now()
	result, err := client.ExtractText(r.Context(), imageBytes, contentType)
	if err != nil {
		fail(w, 502, "text extraction is temporarily unavailable")
		return
	}
	if err := s.recordVisionEvent(r, "ocr", result.WordCount, result.ImageWidth, result.ImageHeight, time.Since(started)); err != nil {
		fail(w, 500, "could not save analysis summary")
		return
	}
	writeJSON(w, 200, result)
}

func (s *Server) recordVisionEvent(r *http.Request, capability string, count, width, height int, elapsed time.Duration) error {
	_, err := s.db.Exec(r.Context(),
		`INSERT INTO vision_events(user_id, capability, result_count, image_width, image_height, processing_ms)
		 VALUES($1, $2, $3, $4, $5, $6)`,
		userID(r), capability, count, width, height, elapsed.Milliseconds())
	return err
}

func (s *Server) visionHistory(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(r.Context(),
		`SELECT id, capability, result_count, image_width, image_height, processing_ms, created_at
		 FROM vision_events WHERE user_id=$1 ORDER BY created_at DESC LIMIT 100`, userID(r))
	if err != nil {
		fail(w, 500, "could not load vision activity")
		return
	}
	defer rows.Close()
	events := make([]visionEvent, 0)
	for rows.Next() {
		var event visionEvent
		if err := rows.Scan(&event.ID, &event.Capability, &event.ResultCount, &event.ImageWidth, &event.ImageHeight, &event.ProcessingMS, &event.CreatedAt); err != nil {
			fail(w, 500, "could not load vision activity")
			return
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		fail(w, 500, "could not load vision activity")
		return
	}
	writeJSON(w, 200, map[string]any{"events": events})
}
