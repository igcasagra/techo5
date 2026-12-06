//go:build !dot && !spot

package display

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestFacePreview writes a contact sheet of the face's expressions to $FACE_PREVIEW_DIR, to look at
// them without a device. It does nothing unless that variable is set.
func TestFacePreview(t *testing.T) {
	dir := os.Getenv("FACE_PREVIEW_DIR")
	if dir == "" {
		t.Skip("FACE_PREVIEW_DIR not set")
	}
	const cell = 360
	phases := []string{"idle", "listening", "thinking", "replying", "lingering", "sleepy", "alert", "confused", "happy"}
	cols := 3
	rows := (len(phases) + cols - 1) / cols
	sheet := image.NewRGBA(image.Rect(0, 0, cell*cols, cell*rows))
	ground := color.RGBA{14, 14, 18, 255}
	for i, ph := range phases {
		tile := image.NewRGBA(image.Rect(0, 0, cell, cell))
		fillCanvas(tile, ground)
		faceState.set = false
		v := &eqView{style: "face", phase: ph}
		if ph == "replying" || ph == "listening" {
			v.level = []float64{0.5, 0.6, 0.4, 0.55}
		}
		drawFace(tile, tile.Rect, v, time.Date(2026, 12, 6, 12, 0, 3, 0, time.UTC), ground)
		x, y := (i%cols)*cell, (i/cols)*cell
		for yy := 0; yy < cell; yy++ {
			for xx := 0; xx < cell; xx++ {
				sheet.SetRGBA(x+xx, y+yy, tile.RGBAAt(xx, yy))
			}
		}
	}
	f, err := os.Create(filepath.Join(dir, "rostos.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, sheet); err != nil {
		t.Fatal(err)
	}
}
