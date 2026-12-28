package ImageDownloader

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestDownloadImageAcceptsSupportedTypes(t *testing.T) {
	types := []string{mimeJPEG, mimePNG, mimeGIF, mimeWEBP}

	for _, mimeType := range types {
		t.Run(mimeType, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", mimeType)
				_, _ = w.Write([]byte("fake-image-bytes"))
			}))
			defer srv.Close()

			dest := filepath.Join(t.TempDir(), "out.img")
			resp, err := DownloadImage(dest, srv.URL)
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != 200 || resp.Mime != mimeType {
				t.Fatalf("respuesta inesperada: %+v", resp)
			}
			if !Exists(dest) {
				t.Fatal("no se guardó el archivo")
			}
		})
	}
}

func TestDownloadImageRejectsTIFF(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/tiff")
		_, _ = w.Write([]byte("II*\x00"))
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "out.tif")
	resp, err := DownloadImage(dest, srv.URL)
	if err != ErrInvalidDataType {
		t.Fatalf("error = %v, se esperaba ErrInvalidDataType", err)
	}
	if resp.StatusCode != 415 {
		t.Fatalf("status = %d, se esperaba 415", resp.StatusCode)
	}
	if Exists(dest) {
		t.Fatal("no debía guardarse un TIFF")
	}
}

func TestDownloadImageServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "missing", http.StatusNotFound)
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "out.jpg")
	resp, err := DownloadImage(dest, srv.URL)
	if err != ErrServerError {
		t.Fatalf("error = %v, se esperaba ErrServerError", err)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, se esperaba 404", resp.StatusCode)
	}
	if Exists(dest) {
		t.Fatal("no debía guardarse el archivo")
	}
}
