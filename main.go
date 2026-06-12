package main

import (
	"context"
	"math/rand"

	"github.com/fastly/compute-sdk-go/fsthttp"
)

func main() {
	fsthttp.ServeFunc(handleRequest)
}

func handleRequest(ctx context.Context, w fsthttp.ResponseWriter, r *fsthttp.Request) {
	path := r.URL.Path

	if path == "/favicon.ico" {
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.WriteHeader(fsthttp.StatusOK)
		w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><rect width="100" height="100" rx="20" fill="#ff282d"/><text x="50" y="72" font-size="60" text-anchor="middle" fill="#fff" font-family="system-ui" font-weight="700">AB</text></svg>`))
		return
	}

	if path != "/" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(fsthttp.StatusNotFound)
		w.Write([]byte("Not Found"))
		return
	}

	bucket := ""
	cookie, err := r.Cookie("bucket")
	if err == nil && (cookie.Value == "A" || cookie.Value == "B") {
		bucket = cookie.Value
	}
	cookieDetected := bucket != ""

	source := ""
	forceParam := r.URL.Query().Get("force")

	switch forceParam {
	case "A":
		bucket = "A"
		source = "Manually forced via dashboard"
	case "B":
		bucket = "B"
		source = "Manually forced via dashboard"
	case "clear":
		if rand.Intn(2) == 0 {
			bucket = "A"
		} else {
			bucket = "B"
		}
		source = "Re-randomized (cookie cleared)"
		cookieDetected = false
	default:
		if bucket != "" {
			source = "Persisted from existing cookie"
		} else {
			if rand.Intn(2) == 0 {
				bucket = "A"
			} else {
				bucket = "B"
			}
			source = "Randomly assigned (new visitor)"
			cookieDetected = false
		}
	}

	html := buildPage(bucket, source, cookieDetected)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-AB-Bucket", bucket)
	w.Header().Set("X-AB-Source", source)
	fsthttp.SetCookie(w.Header(), &fsthttp.Cookie{
		Name:     "bucket",
		Value:    bucket,
		Path:     "/",
		MaxAge:   86400,
		SameSite: fsthttp.SameSiteLaxMode,
	})
	w.WriteHeader(fsthttp.StatusOK)
	w.Write([]byte(html))
}

func buildPage(bucket, source string, cookieDetected bool) string {
	return "<html><body>placeholder</body></html>"
}

func tern(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}
