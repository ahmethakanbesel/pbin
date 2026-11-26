package handler

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestQR(t *testing.T) {
	tests := []struct {
		name       string
		text       string
		wantStatus int
	}{
		{"share url", "https://pbin.example.com/abc123/info", http.StatusOK},
		{"missing text", "", http.StatusBadRequest},
		{"too long", strings.Repeat("a", maxQRText+1), http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/qr?text="+url.QueryEscape(tt.text), nil)
			rec := httptest.NewRecorder()
			QR(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantStatus != http.StatusOK {
				return
			}
			if ct := rec.Header().Get("Content-Type"); ct != "image/svg+xml" {
				t.Errorf("Content-Type = %q, want image/svg+xml", ct)
			}
			body := rec.Body.String()
			if !strings.HasPrefix(body, "<svg ") || !strings.Contains(body, `<path fill="#000" d="M`) {
				t.Errorf("body is not a QR SVG: %.120s", body)
			}
		})
	}
}
