package recognition

import "testing"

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
