package gzipc

import (
	"bytes"
	"compress/gzip"
	"log"
	"net/http"
	"strings"
	"sync"
)

type cachedResponse struct {
	headers        http.Header
	compressedBody []byte
	statusCode     int
}

func (r cachedResponse) writeTo(w http.ResponseWriter) {
	for k, vals := range r.headers {
		for _, v := range vals {
			w.Header().Set(k, v)
		}
	}
	w.WriteHeader(r.statusCode)
	w.Write(r.compressedBody)
}

// New creates a static gzip cache.
// It caches the compressed responses for each path. Every path is compressed only once and then cached in memory.
// Only suitable for static content. The Cache is not invalidated, so if the content changes, the cache will still
// serve the old content.
// The cache is not limited in size, so it can grow indefinitely. Use with caution.
func New(next http.Handler, debug bool) http.Handler {
	var mu sync.RWMutex
	cache := make(map[string]cachedResponse)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") || strings.HasSuffix(path, ".pdf") {
			next.ServeHTTP(w, r)
			return
		}

		mu.RLock()
		cached, found := cache[path]
		mu.RUnlock()

		if !found {
			mu.Lock()
			cached, found = cache[path]
			if !found {
				recorder := newRecorder(path)
				recorder.Header().Set("Content-Encoding", "gzip")
				recorder.Header().Set("Vary", "Accept-Encoding")
				next.ServeHTTP(recorder, r)
				compressedData := recorder.Bytes()
				if debug {
					log.Printf("create cache entry %s: %d->%d (%0.1f%%)", path, recorder.size, len(compressedData), float64(len(compressedData))/float64(recorder.size)*100)
				}
				cached = cachedResponse{
					compressedBody: compressedData,
					headers:        recorder.headers,
					statusCode:     recorder.statusCode,
				}
				if recorder.statusCode == http.StatusOK {
					cache[path] = cached
				} else {
					log.Printf("not caching %s because of status code %d", path, recorder.statusCode)
				}
			}
			mu.Unlock()
		}

		cached.writeTo(w)
	})
}

func newRecorder(path string) *responseRecorder {
	contentType := "application/octet-stream"
	if strings.HasSuffix(path, ".html") {
		contentType = "text/html; charset=utf-8"
	} else if strings.HasSuffix(path, ".css") {
		contentType = "text/css; charset=utf-8"
	} else if strings.HasSuffix(path, ".js") {
		contentType = "application/javascript; charset=utf-8"
	} else if strings.HasSuffix(path, ".svg") {
		contentType = "image/svg+xml"
	} else if strings.HasSuffix(path, ".png") {
		contentType = "image/png"
	} else if strings.HasSuffix(path, ".pdf") {
		contentType = "application/pdf"
	} else if strings.HasSuffix(path, ".jpg") || strings.HasSuffix(path, ".jpeg") {
		contentType = "image/jpeg"
	} else if strings.HasSuffix(path, ".wasm") {
		contentType = "application/wasm"
	} else {
		log.Printf("unknown content type for %s, using %s", path, contentType)
	}

	b := bytes.Buffer{}
	gzw := gzip.NewWriter(&b)
	header := make(http.Header)
	header.Set("Content-Type", contentType)
	return &responseRecorder{
		headers:        header,
		compressedData: &b,
		gzw:            gzw,
	}
}

type responseRecorder struct {
	headers        http.Header
	compressedData *bytes.Buffer
	statusCode     int
	size           int
	gzw            *gzip.Writer
}

func (rec *responseRecorder) Header() http.Header {
	return rec.headers
}

func (rec *responseRecorder) WriteHeader(statusCode int) {
	rec.statusCode = statusCode
}

func (rec *responseRecorder) Write(b []byte) (int, error) {
	n, err := rec.gzw.Write(b)
	rec.size += n
	return n, err
}

func (rec *responseRecorder) Bytes() []byte {
	rec.gzw.Close()
	return rec.compressedData.Bytes()
}
