package recognition

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "net/http"
 "net/url"
 "strings"
 "time"
)

type Client struct { endpoint string; http *http.Client; apiKey string }
type Face struct {
 TopRow float64 `json:"top_row"`
 LeftCol float64 `json:"left_col"`
 BottomRow float64 `json:"bottom_row"`
 RightCol float64 `json:"right_col"`
}
type ImageQuality struct {
 Brightness float64 `json:"brightness"`
 Contrast float64 `json:"contrast"`
 Sharpness float64 `json:"sharpness"`
 Assessment string `json:"assessment"`
 Notes []string `json:"notes"`
 Method string `json:"method"`
}
type Result struct {
 Faces []Face `json:"faces"`
 ImageWidth int `json:"image_width"`
 ImageHeight int `json:"image_height"`
 Model string `json:"model"`
 Quality ImageQuality `json:"quality"`
}

func New(endpoint string) (*Client,error) { return newClient(endpoint, "") }

func NewWithKey(endpoint, apiKey string) (*Client,error) {
	if strings.TrimSpace(apiKey) == "" { return nil, errors.New("vision worker API key is not configured") }
	return newClient(endpoint, apiKey)
}

func newClient(endpoint, apiKey string) (*Client,error) {
 endpoint=strings.TrimRight(strings.TrimSpace(endpoint),"/")
 u,err:=url.ParseRequestURI(endpoint)
 if err!=nil || (u.Scheme!="http" && u.Scheme!="https") || u.Host=="" { return nil,errors.New("OpenCV service URL must be a valid HTTP(S) URL") }
 return &Client{endpoint:endpoint,http:&http.Client{Timeout:30*time.Second},apiKey:strings.TrimSpace(apiKey)},nil
}
func (c *Client) AnalyzeImage(ctx context.Context, image []byte, contentType string) (Result, error) {
	if len(image) == 0 {
		return Result{}, errors.New("image file is empty")
	}
	if contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/webp" {
		return Result{}, errors.New("unsupported image content type")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint+"/detect", bytes.NewReader(image))
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Content-Type", contentType)
	if c.apiKey != "" { req.Header.Set("Authorization", "Bearer "+c.apiKey) }
	resp, err := c.http.Do(req)
	if err != nil {
		return Result{}, fmt.Errorf("call OpenCV service: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Result{}, fmt.Errorf("OpenCV service returned HTTP %d", resp.StatusCode)
	}
	var result Result
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return Result{}, fmt.Errorf("decode OpenCV response: %w", err)
	}
	if result.Faces == nil {
		result.Faces = []Face{}
	}
	return result, nil
}
