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
	client, err := recognition.NewWithKey(s.cfg.RecognitionURL, s.cfg.WorkerAPIKey)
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
	client, err := recognition.NewWithKey(s.cfg.RecognitionURL, s.cfg.WorkerAPIKey)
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


type visionDailyCount struct {
	Day   string `json:"day"`
	Count int64  `json:"count"`
}

func (s *Server) visionAnalytics(w http.ResponseWriter, r *http.Request) {
	id := userID(r)
	var faceAnalyses, objectAnalyses, ocrAnalyses, objectsDetected, wordsExtracted, averageProcessingMS int64
	err := s.db.QueryRow(r.Context(), `
		SELECT
			(SELECT COUNT(*) FROM recognition_events WHERE user_id=$1),
			(SELECT COUNT(*) FROM vision_events WHERE user_id=$1 AND capability='object_detection'),
			(SELECT COUNT(*) FROM vision_events WHERE user_id=$1 AND capability='ocr'),
			(SELECT COALESCE(SUM(result_count),0) FROM vision_events WHERE user_id=$1 AND capability='object_detection'),
			(SELECT COALESCE(SUM(result_count),0) FROM vision_events WHERE user_id=$1 AND capability='ocr'),
			(SELECT COALESCE(AVG(processing_ms),0)::bigint FROM vision_events WHERE user_id=$1)`,
		id).Scan(&faceAnalyses, &objectAnalyses, &ocrAnalyses, &objectsDetected, &wordsExtracted, &averageProcessingMS)
	if err != nil {
		fail(w, 500, "could not load vision analytics")
		return
	}

	rows, err := s.db.Query(r.Context(), `
		SELECT TO_CHAR(day, 'YYYY-MM-DD'), SUM(total)::bigint
		FROM (
			SELECT created_at::date AS day, COUNT(*) AS total
			FROM recognition_events
			WHERE user_id=$1 AND created_at >= NOW() - INTERVAL '6 days'
			GROUP BY created_at::date
			UNION ALL
			SELECT created_at::date AS day, COUNT(*) AS total
			FROM vision_events
			WHERE user_id=$1 AND created_at >= NOW() - INTERVAL '6 days'
			GROUP BY created_at::date
		) daily
		GROUP BY day ORDER BY day`, id)
	if err != nil {
		fail(w, 500, "could not load vision analytics")
		return
	}
	defer rows.Close()
	daily := make([]visionDailyCount, 0, 7)
	for rows.Next() {
		var item visionDailyCount
		if err := rows.Scan(&item.Day, &item.Count); err != nil {
			fail(w, 500, "could not load vision analytics")
			return
		}
		daily = append(daily, item)
	}
	if err := rows.Err(); err != nil {
		fail(w, 500, "could not load vision analytics")
		return
	}
	total := faceAnalyses + objectAnalyses + ocrAnalyses
	writeJSON(w, 200, map[string]any{
		"total_analyses": total,
		"face_analyses": faceAnalyses,
		"object_analyses": objectAnalyses,
		"ocr_analyses": ocrAnalyses,
		"objects_detected": objectsDetected,
		"words_extracted": wordsExtracted,
		"average_processing_ms": averageProcessingMS,
		"daily_activity": daily,
	})
}
