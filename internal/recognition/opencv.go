package recognition

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "net/http"
 "net/url"
 "mime"
 "mime/multipart"
 "net/textproto"
 "strings"
 "time"
)

type Client struct { endpoint string; http *http.Client }
type Face struct {
 TopRow float64 `json:"top_row"`
 LeftCol float64 `json:"left_col"`
 BottomRow float64 `json:"bottom_row"`
 RightCol float64 `json:"right_col"`
}
type Result struct { Faces []Face `json:"faces"` }

func New(endpoint string) (*Client,error) {
 endpoint=strings.TrimRight(strings.TrimSpace(endpoint),"/")
 u,err:=url.ParseRequestURI(endpoint)
 if err!=nil || (u.Scheme!="http" && u.Scheme!="https") || u.Host=="" { return nil,errors.New("OpenCV service URL must be a valid HTTP(S) URL") }
 return &Client{endpoint:endpoint,http:&http.Client{Timeout:30*time.Second}},nil
}
func (c *Client) AnalyzeImage(ctx context.Context, image []byte, contentType string) (Result, error) {
	if len(image) == 0 {
		return Result{}, errors.New("image file is empty")
	}
	if contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/webp" {
		return Result{}, errors.New("unsupported image content type")
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", mime.FormatMediaType("form-data", map[string]string{"name": "file", "filename": "upload"}))
	header.Set("Content-Type", contentType)
	part, err := writer.CreatePart(header)
	if err != nil {
		return Result{}, fmt.Errorf("create OpenCV upload: %w", err)
	}
	if _, err := part.Write(image); err != nil {
		return Result{}, fmt.Errorf("write OpenCV upload: %w", err)
	}
	if err := writer.Close(); err != nil {
		return Result{}, fmt.Errorf("finish OpenCV upload: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint+"/detect", &body)
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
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
