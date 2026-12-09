//go:build !dot && !spot

package display

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/lib/jarvisdash"
)

func pct(v float64) *float64 { return &v }

// The quote is written the Brazilian way, with the change's sign only when there is a change.
func TestDollarParts(t *testing.T) {
	for _, c := range []struct {
		d             jarvisdash.Dollar
		price, change string
	}{
		{jarvisdash.Dollar{Value: 5.6975, VarPct: pct(0.16)}, "Dólar R$ 5,70", "+0,16%"},
		{jarvisdash.Dollar{Value: 5.4, VarPct: pct(-1.234)}, "Dólar R$ 5,40", "-1,23%"},
		{jarvisdash.Dollar{Value: 5.4, VarPct: pct(0)}, "Dólar R$ 5,40", "0,00%"},
		{jarvisdash.Dollar{Value: 5.4, VarPct: pct(-0.002)}, "Dólar R$ 5,40", "0,00%"},
		{jarvisdash.Dollar{Value: 5.4}, "Dólar R$ 5,40", ""},
	} {
		price, change := dollarParts(c.d)
		if price != c.price || change != c.change {
			t.Errorf("%+v: got %q %q, want %q %q", c.d, price, change, c.price, c.change)
		}
	}
}

// A rise is green, a fall red, and no move the quiet gray.
func TestDollarInk(t *testing.T) {
	for change, want := range map[string]color.Color{"+0,16%": dollarUp, "-1,23%": dollarDown, "0,00%": dim, "": dim} {
		if got := dollarInk(change); got != want {
			t.Errorf("dollarInk(%q) = %v, want %v", change, got, want)
		}
	}
}

// The dollar changes the Face clock only with a recent, whole quote: a stale or missing one leaves the
// clock exactly as it was, and at night there is no dollar.
func TestDollarOnTheClock(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	previewFont(t)
	if err := config.Set().Screen().ClockStyle(styleFaceClock); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = config.Set().Screen().ClockStyle("") })
	cardFlip.Store(0)
	at := time.Date(2026, 12, 9, 14, 0, 0, 0, time.Local)
	for jarvisCardOn(at, cardSnapshot(at)) { // a moment when the clock, not the agenda, is up
		at = at.Add(cardEvery)
	}
	render := func(now time.Time, j jarvisdash.Snapshot) *image.RGBA {
		img := image.NewRGBA(image.Rect(0, 0, showWide, showHigh))
		newRenderer(img).draw(scene{now: now, phase: "idle", jarvis: j})
		return img
	}
	quote := func(d jarvisdash.Dollar, age time.Duration) jarvisdash.Snapshot {
		return jarvisdash.Snapshot{Configured: true, OK: true, At: at.Add(-age), Dollar: d}
	}
	good := jarvisdash.Dollar{Value: 5.6975, VarPct: pct(0.16)}
	plain := render(at, jarvisdash.Snapshot{})
	with := render(at, quote(good, time.Minute))
	if bytes.Equal(with.Pix, plain.Pix) {
		t.Fatal("a fresh quote did not change the clock")
	}
	for name, j := range map[string]jarvisdash.Snapshot{
		"stale quote":    quote(jarvisdash.Dollar{Value: 5.69, Stale: true}, time.Minute),
		"old answer":     quote(good, 10*time.Minute),
		"error section":  quote(jarvisdash.Dollar{Failure: "sem cotação ainda"}, time.Minute),
		"server missing": quote(jarvisdash.Dollar{}, time.Minute),
	} {
		if !bytes.Equal(render(at, j).Pix, render(at, quote(jarvisdash.Dollar{}, time.Minute)).Pix) {
			t.Errorf("%s: the clock changed without a usable quote", name)
		}
	}
	if err := config.Set().Screen().Night("22-7"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = config.Set().Screen().Night("") })
	night := time.Date(2026, 12, 9, 3, 0, 0, 0, time.Local)
	if dollarShown(scene{now: night, jarvis: jarvisdash.Snapshot{Configured: true, OK: true, At: night, Dollar: good}}) {
		t.Error("the dollar was on the clock at night")
	}
	if dir := os.Getenv("SHOW_PREVIEW"); dir != "" {
		f, err := os.Create(filepath.Join(dir, "jarvis-dolar-relogio.png"))
		if err != nil {
			t.Fatal(err)
		}
		_ = png.Encode(f, with)
		f.Close()
	}
}
