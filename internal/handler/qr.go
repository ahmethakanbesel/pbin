package handler

import (
	"fmt"
	"net/http"
	"strings"

	"rsc.io/qr"
)

// maxQRText caps the text a QR code is generated for. Share URLs are far shorter;
// the limit keeps the endpoint from rendering arbitrarily large codes.
const maxQRText = 1024

// QR handles GET /api/qr?text=... — renders text as a QR code SVG image.
func QR(w http.ResponseWriter, r *http.Request) {
	securityHeaders(w)
	text := r.URL.Query().Get("text")
	if text == "" || len(text) > maxQRText {
		http.Error(w, "text is required and must be at most 1024 bytes", http.StatusBadRequest)
		return
	}
	svg, err := qrSVG(text)
	if err != nil {
		http.Error(w, "could not encode QR code", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	w.Header().Set("Cache-Control", "public, max-age=86400, immutable")
	w.Write([]byte(svg))
}

// qrSVG encodes text as a QR code and returns it as a standalone SVG document:
// black modules on a white background with the standard 4-module quiet zone.
// Colours are fixed (not themed) so phone cameras can scan it in dark mode too.
func qrSVG(text string) (string, error) {
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		return "", err
	}
	const quiet = 4
	size := code.Size + 2*quiet

	var path strings.Builder
	for y := 0; y < code.Size; y++ {
		for x := 0; x < code.Size; x++ {
			if !code.Black(x, y) {
				continue
			}
			// Merge horizontal runs of dark modules into one rectangle.
			run := 1
			for x+run < code.Size && code.Black(x+run, y) {
				run++
			}
			fmt.Fprintf(&path, "M%d %dh%dv1h-%dz", x+quiet, y+quiet, run, run)
			x += run - 1
		}
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges">`+
		`<rect width="100%%" height="100%%" fill="#fff"/><path fill="#000" d="%s"/></svg>`,
		size, size, path.String()), nil
}
