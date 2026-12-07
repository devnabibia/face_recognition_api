package recognition

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type ObjectDetection struct {
	Label      string  `json:"label"`
	Confidence float64 `json:"confidence"`
	Box        Face    `json:"box"`
}

type ObjectsResult struct {
	Objects     []ObjectDetection `json:"objects"`
	ObjectCount int               `json:"object_count"`
	ImageWidth  int               `json:"image_width"`
	ImageHeight int               `json:"image_height"`
	Model       string            `json:"model"`
}

type OCRWordBox struct {
	Left   int `json:"left"`
	Top    int `json:"top"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

type OCRWord struct {
	Text       string     `json:"text"`
	Confidence float64    `json:"confidence"`
	Box        OCRWordBox `json:"box"`
}

type OCRResult struct {
	Text       string    `json:"text"`
	WordCount  int       `json:"word_count"`
	Words      []OCRWord `json:"words"`
	Engine     string    `json:"engine"`
	Truncated  bool      `json:"truncated"`
	ImageWidth int       `json:"image_width"`
	ImageHeight int      `json:"image_height"`
}

func (c *Client) postImage(ctx context.Context, path string, image []byte, contentType string, out any) error {
	if len(image) == 0 {
		return errors.New("image file is empty")
	}
	if contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/webp" {
		return errors.New("unsupported image content type")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint+path, bytes.NewReader(image))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", contentType)
	if c.apiKey != "" { req.Header.Set("Authorization", "Bearer "+c.apiKey) }
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("call vision worker: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("vision worker returned HTTP %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decode vision response: %w", err)
	}
	return nil
}

func (c *Client) DetectObjects(ctx context.Context, image []byte, contentType string) (ObjectsResult, error) {
	var result ObjectsResult
	err := c.postImage(ctx, "/objects", image, contentType, &result)
	if result.Objects == nil {
		result.Objects = []ObjectDetection{}
	}
	return result, err
}

func (c *Client) ExtractText(ctx context.Context, image []byte, contentType string) (OCRResult, error) {
	var result OCRResult
	err := c.postImage(ctx, "/ocr", image, contentType, &result)
	if result.Words == nil {
		result.Words = []OCRWord{}
	}
	return result, err
}
