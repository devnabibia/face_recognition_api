package recognition

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type uploadRoundTripFunc func(*http.Request) (*http.Response, error)

func (f uploadRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestAnalyzeImageSendsMultipartImage(t *testing.T) {
	client, err := New("http://opencv:8090")
	if err != nil {
		t.Fatal(err)
	}
	payload := []byte("sample-image-bytes")
	client.http = &http.Client{Transport: uploadRoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost || r.URL.Path != "/detect" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		mediaType := r.Header.Get("Content-Type")
		if mediaType != "image/png" {
			t.Fatalf("expected image/png content type, got %q", mediaType)
		}
		got, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(payload) {
			t.Fatalf("uploaded bytes do not match")
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(`{"faces":[]}`)),
		}, nil
	})}
	result, err := client.AnalyzeImage(context.Background(), payload, "image/png")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Faces) != 0 {
		t.Fatalf("expected no faces, got %+v", result.Faces)
	}
}
