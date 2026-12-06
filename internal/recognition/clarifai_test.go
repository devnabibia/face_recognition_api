package recognition

import "testing"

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
