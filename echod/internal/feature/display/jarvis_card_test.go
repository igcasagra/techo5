//go:build !dot && !spot

package display

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/lib/jarvisdash"
)

func cardSnapshot(now time.Time, items ...jarvisdash.Event) jarvisdash.Snapshot {
	return jarvisdash.Snapshot{Configured: true, OK: true, At: now,
		Agenda: jarvisdash.Agenda{Date: "2026-12-06", Today: len(items), Items: items}}
}

// The card and the clock take turns, a tap on the card brings the clock back, and nothing turns without
// an address and a token for the server, or at night.
func TestJarvisCardTurns(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	cardFlip.Store(0)
	t.Cleanup(func() { cardFlip.Store(0) })
	day := time.Date(2026, 12, 6, 14, 0, 0, 0, time.Local)
	j := cardSnapshot(day)
	var on, off int
	for i := 0; i < 8; i++ {
		if jarvisCardOn(day.Add(time.Duration(i)*cardEvery), j) {
			on++
		} else {
			off++
		}
	}
	if on != 4 || off != 4 {
		t.Errorf("in 8 turns the card was up %d and the clock %d, want 4 and 4", on, off)
	}
	if jarvisCardOn(day, jarvisdash.Snapshot{}) || jarvisCardOn(day.Add(cardEvery), jarvisdash.Snapshot{}) {
		t.Error("the card came up with no server set")
	}
	now := day
	if !jarvisCardOn(now, j) {
		now = now.Add(cardEvery)
	}
	cardFlip.Add(1)
	if jarvisCardOn(now, j) {
		t.Error("the card stayed up after a tap")
	}
}

func TestJarvisCardNeverAtNight(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	if err := config.Set().Screen().Night("22-7"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = config.Set().Screen().Night("") })
	night := time.Date(2026, 12, 6, 3, 0, 0, 0, time.Local)
	for i := 0; i < 4; i++ {
		if jarvisCardOn(night.Add(time.Duration(i)*cardEvery), cardSnapshot(night)) {
			t.Fatal("the card came up at night")
		}
	}
}

// The card draws something other than the clock, whole, and with a preview written when SHOW_PREVIEW is set.
func TestJarvisCardDraws(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	previewFont(t)
	if err := config.Set().Screen().ClockStyle(styleFaceClock); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = config.Set().Screen().ClockStyle("") })
	cardFlip.Store(0)
	at := time.Date(2026, 12, 6, 14, 0, 0, 0, time.Local)
	if !jarvisCardOn(at, cardSnapshot(at)) {
		at = at.Add(cardEvery)
	}
	clockAt := at.Add(cardEvery)
	ev := func(start, end, title string) jarvisdash.Event {
		return jarvisdash.Event{Start: start, End: end, Title: title}
	}
	cases := map[string]jarvisdash.Snapshot{
		"cheia": cardSnapshot(at, ev("09:00", "10:00", "Reunião com a diretoria da Viaconnect sobre o projeto de rede"),
			ev("14:30", "15:00", "Scan Greenbone - Coprel"), ev("16:00", "17:00", "Dentista"), ev("18:00", "19:00", "Quarto")),
		"vazia": cardSnapshot(at),
		"velha": {Configured: true, OK: true, At: at.Add(-time.Hour)},
		"fora":  {Configured: true},
	}
	render := func(s scene) *image.RGBA {
		img := image.NewRGBA(image.Rect(0, 0, showWide, showHigh))
		newRenderer(img).draw(s)
		return img
	}
	clock := render(scene{now: clockAt, phase: "idle", jarvis: cases["cheia"]})
	for name, j := range cases {
		img := render(scene{now: at, phase: "idle", jarvis: j})
		if bytes.Equal(img.Pix, clock.Pix) {
			t.Errorf("%s: the card drew the clock", name)
		}
		if dir := os.Getenv("SHOW_PREVIEW"); dir != "" {
			f, err := os.Create(filepath.Join(dir, "jarvis-card-"+name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(f, img); err != nil {
				t.Fatal(err)
			}
			f.Close()
		}
	}
	if dir := os.Getenv("SHOW_PREVIEW"); dir != "" {
		f, err := os.Create(filepath.Join(dir, "jarvis-card-relogio.png"))
		if err == nil {
			_ = png.Encode(f, clock)
			f.Close()
		}
	}
}
