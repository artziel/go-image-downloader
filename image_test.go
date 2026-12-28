package ImageDownloader

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/image/tiff"
	"golang.org/x/image/webp"
)

// 1x1 lossless WebP. golang.org/x/image/webp can decode it, but cannot encode.
var sampleWebP = []byte{
	0x52, 0x49, 0x46, 0x46, 0x1a, 0x00, 0x00, 0x00, 0x57, 0x45, 0x42, 0x50,
	0x56, 0x50, 0x38, 0x4c, 0x0d, 0x00, 0x00, 0x00, 0x2f, 0x00, 0x00, 0x00,
	0x00, 0x07, 0x10, 0x11, 0x11, 0x88, 0x88, 0xfe, 0x07, 0x00,
}

func sampleImage() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 40, 30))
	for y := 0; y < 30; y++ {
		for x := 0; x < 40; x++ {
			img.Set(x, y, color.RGBA{R: 180, G: 40, B: 40, A: 255})
		}
	}
	return img
}

func writeJPEG(t *testing.T, path string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := jpeg.Encode(f, sampleImage(), &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
}

func writePNG(t *testing.T, path string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, sampleImage()); err != nil {
		t.Fatal(err)
	}
}

func writeGIF(t *testing.T, path string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := gif.Encode(f, sampleImage(), nil); err != nil {
		t.Fatal(err)
	}
}

func writeTIFF(t *testing.T, path string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := tiff.Encode(f, sampleImage(), nil); err != nil {
		t.Fatal(err)
	}
}

func writeWebP(t *testing.T, path string) {
	t.Helper()
	if _, err := webp.Decode(bytes.NewReader(sampleWebP)); err != nil {
		t.Fatalf("sample WebP is invalid: %v", err)
	}
	if err := os.WriteFile(path, sampleWebP, 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertThumbJPEG(t *testing.T, path string, size int) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	cfg, format, err := image.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	if format != "jpeg" {
		t.Fatalf("formato de salida = %s, se esperaba jpeg", format)
	}
	if cfg.Width != size || cfg.Height != size {
		t.Fatalf("tamaño = %dx%d, se esperaba %dx%d", cfg.Width, cfg.Height, size, size)
	}
}

func TestCreateThumbAcceptsSupportedFormats(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name  string
		write func(*testing.T, string)
	}{
		{name: "in.jpg", write: writeJPEG},
		{name: "in.png", write: writePNG},
		{name: "in.gif", write: writeGIF},
		{name: "in.webp", write: writeWebP},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := filepath.Join(dir, tc.name)
			out := filepath.Join(dir, tc.name+".thumb.jpg")
			tc.write(t, src)

			if err := CreateThumb(src, out, 16); err != nil {
				t.Fatal(err)
			}
			assertThumbJPEG(t, out, 16)
		})
	}
}

func TestCreateThumbRejectsTIFF(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "in.tif")
	out := filepath.Join(dir, "out.jpg")
	writeTIFF(t, src)

	err := CreateThumb(src, out, 16)
	if err != ErrInvalidDataType {
		t.Fatalf("error = %v, se esperaba ErrInvalidDataType", err)
	}
	if Exists(out) {
		t.Fatal("no debía crearse la miniatura TIFF")
	}
}

func TestCreateThumbMissingFile(t *testing.T) {
	dir := t.TempDir()
	err := CreateThumb(filepath.Join(dir, "missing.jpg"), filepath.Join(dir, "out.jpg"), 16)
	if err == nil {
		t.Fatal("se esperaba error para un archivo inexistente")
	}
}

func TestCreateThumbRejectsNonImage(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "notes.txt")
	out := filepath.Join(dir, "out.jpg")
	if err := os.WriteFile(src, []byte("esto no es una imagen"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := CreateThumb(src, out, 16); err == nil {
		t.Fatal("se esperaba error para un archivo que no es imagen")
	}
	if Exists(out) {
		t.Fatal("no debía crearse la miniatura")
	}
}
