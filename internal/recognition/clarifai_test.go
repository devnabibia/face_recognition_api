package recognition

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestValidateImageURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		ok   bool
	}{
		{name: "public HTTPS", url: "https://images.example.com/person.jpg", ok: true},
		{name: "HTTP rejected", url: "http://images.example.com/person.jpg"},
		{name: "localhost rejected", url: "https://localhost/person.jpg"},
		{name: "private IPv4 rejected", url: "https://192.168.1.10/person.jpg"},
		{name: "loopback IPv4 rejected", url: "https://127.0.0.1/person.jpg"},
		{name: "private IPv6 rejected", url: "https://[fc00::1]/person.jpg"},
		{name: "credentials rejected", url: "https://user:pass@example.com/person.jpg"},
		{name: "missing host rejected", url: "https:///person.jpg"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateImageURL(tt.url)
			if tt.ok && err != nil {
				t.Fatalf("expected valid URL, got %v", err)
			}
			if !tt.ok && err == nil {
				t.Fatal("expected URL to be rejected")
			}
		})
	}
}

func TestNewRequiresHTTPSAndCredentials(t *testing.T) {
	if _, err := New("http://api.example.com/workflow", "secret"); err == nil {
		t.Fatal("expected HTTP endpoint to be rejected")
	}
	if _, err := New("https://api.example.com/workflow", ""); err == nil {
		t.Fatal("expected empty API key to be rejected")
	}
}


type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func TestAnalyzeParsesFaceRegions(t *testing.T) {
	client, err := New("https://api.clarifai.test/workflows/Face/results", "test-pat")
	if err != nil {
		t.Fatal(err)
	}
	client.http = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", req.Method)
		}
		if got := req.Header.Get("Authorization"); got != "Key test-pat" {
			t.Fatalf("unexpected authorization header: %q", got)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body: io.NopCloser(strings.NewReader(`{"status":{"code":10000,"description":"Ok"},"results":[{"outputs":[{"data":{"regions":[{"region_info":{"bounding_box":{"top_row":0.1,"left_col":0.2,"bottom_row":0.8,"right_col":0.7}}}]}}]}]}`)),
		}, nil
	})}
	result, err := client.Analyze(context.Background(), "https://images.example.com/person.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Faces) != 1 {
		t.Fatalf("expected one detected face, got %d", len(result.Faces))
	}
	if result.Faces[0].TopRow != 0.1 || result.Faces[0].RightCol != 0.7 {
		t.Fatalf("unexpected face bounding box: %+v", result.Faces[0])
	}
}
