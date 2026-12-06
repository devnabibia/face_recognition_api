package recognition

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	endpoint string
	apiKey   string
	http     *http.Client
}

type Face struct {
	TopRow    float64 `json:"top_row"`
	LeftCol   float64 `json:"left_col"`
	BottomRow float64 `json:"bottom_row"`
	RightCol  float64 `json:"right_col"`
}

type Result struct {
	Faces []Face `json:"faces"`
}

type requestBody struct {
	Inputs []input `json:"inputs"`
}

type input struct {
	Data imageData `json:"data"`
}

type imageData struct {
	Image imageURL `json:"image"`
}

type imageURL struct {
	URL string `json:"url"`
}

type responseBody struct {
	Status struct {
		Code        int    `json:"code"`
		Description string `json:"description"`
	} `json:"status"`
	Results []struct {
		Outputs []struct {
			Data struct {
				Regions []struct {
					RegionInfo struct {
						BoundingBox Face `json:"bounding_box"`
					} `json:"region_info"`
				} `json:"regions"`
			} `json:"data"`
		} `json:"outputs"`
	} `json:"results"`
}

func New(endpoint, apiKey string) (*Client, error) {
	if strings.TrimSpace(endpoint) == "" || strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("Clarifai endpoint and API key are required")
	}
	u, err := url.ParseRequestURI(endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return nil, errors.New("Clarifai endpoint must be a valid HTTPS URL")
	}
	return &Client{
		endpoint: endpoint,
		apiKey:   apiKey,
		http:     &http.Client{Timeout: 25 * time.Second},
	}, nil
}

// ValidateImageURL accepts public HTTPS image URLs only. The provider fetches
// this URL, so local and private network addresses must never be forwarded.
func ValidateImageURL(raw string) error {
	u, err := url.ParseRequestURI(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return errors.New("image_url must be a valid public HTTPS URL")
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return errors.New("private image hosts are not allowed")
	}
	if ip := net.ParseIP(host); ip != nil && (ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsUnspecified()) {
		return errors.New("private image addresses are not allowed")
	}
	return nil
}

func (c *Client) Analyze(ctx context.Context, image string) (Result, error) {
	if err := ValidateImageURL(image); err != nil {
		return Result{}, err
	}
	body, err := json.Marshal(requestBody{Inputs: []input{{Data: imageData{Image: imageURL{URL: image}}}}})
	if err != nil {
		return Result{}, fmt.Errorf("encode Clarifai request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return Result{}, fmt.Errorf("create Clarifai request: %w", err)
	}
	req.Header.Set("Authorization", "Key "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return Result{}, fmt.Errorf("call Clarifai: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return Result{}, fmt.Errorf("Clarifai returned HTTP %d", resp.StatusCode)
	}
	var payload responseBody
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&payload); err != nil {
		return Result{}, fmt.Errorf("decode Clarifai response: %w", err)
	}
	if payload.Status.Code != 0 && payload.Status.Code != 10000 {
		return Result{}, fmt.Errorf("Clarifai rejected the request: %s", payload.Status.Description)
	}
	var result Result
	for _, item := range payload.Results {
		for _, output := range item.Outputs {
			for _, region := range output.Data.Regions {
				box := region.RegionInfo.BoundingBox
				if box.TopRow >= 0 && box.LeftCol >= 0 && box.BottomRow <= 1 && box.RightCol <= 1 &&
					box.BottomRow > box.TopRow && box.RightCol > box.LeftCol {
					result.Faces = append(result.Faces, box)
				}
			}
		}
	}
	return result, nil
}
