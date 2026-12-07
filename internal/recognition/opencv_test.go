package recognition

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewRequiresHTTPSEndpoint(t *testing.T) {
	for _, endpoint := range []string{"http://opencv:8090", "https://detector.example.com"} {
		if _, err := New(endpoint); err != nil {
			t.Errorf("New(%q): %v", endpoint, err)
		}
	}
	for _, endpoint := range []string{"", "ftp://opencv:8090", "/detect"} {
		if _, err := New(endpoint); err == nil {
			t.Errorf("New(%q): expected an error", endpoint)
		}
	}
}


func TestDetectObjectsUsesObjectWorkerRoute(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/objects" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if r.Header.Get("Content-Type") != "image/png" {
			t.Fatalf("unexpected content type %s", r.Header.Get("Content-Type"))
		}
		if r.Header.Get("Authorization") != "Bearer worker-secret" {
			t.Fatalf("worker authorization header was not sent")
		}
		_ = json.NewEncoder(w).Encode(ObjectsResult{
			Objects: []ObjectDetection{{Label: "person", Confidence: 0.91}},
			ObjectCount: 1, ImageWidth: 100, ImageHeight: 80, Model: "MobileNet-SSD-VOC",
		})
	}))
	defer server.Close()
	client, err := NewWithKey(server.URL, "worker-secret")
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.DetectObjects(context.Background(), []byte("image"), "image/png")
	if err != nil {
		t.Fatal(err)
	}
	if result.ObjectCount != 1 || result.Objects[0].Label != "person" {
		t.Fatalf("unexpected object result: %+v", result)
	}
}

func TestExtractTextUsesOCRWorkerRoute(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ocr" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(OCRResult{Text: "Hello SmartBrain", WordCount: 2, Engine: "tesseract"})
	}))
	defer server.Close()
	client, err := New(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.ExtractText(context.Background(), []byte("image"), "image/jpeg")
	if err != nil {
		t.Fatal(err)
	}
	if result.WordCount != 2 || result.Text != "Hello SmartBrain" {
		t.Fatalf("unexpected OCR result: %+v", result)
	}
}

func TestNewWithKeyRequiresSecret(t *testing.T) {
	if _, err := NewWithKey("https://detector.example.com", ""); err == nil {
		t.Fatal("expected missing worker key to be rejected")
	}
}
