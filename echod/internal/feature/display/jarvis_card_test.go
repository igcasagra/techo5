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
		t.Errorf("in 8 turns the agenda was up %d and the clock %d, want 4 and 4", on, off)
	}
	if jarvisCardOn(day, jarvisdash.Snapshot{}) || jarvisCardOn(day.Add(cardEvery), jarvisdash.Snapshot{}) {
		t.Error("the card came up with no server set")
	}
	now := day
	for !jarvisCardOn(now, j) {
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
	for !jarvisCardOn(at, cardSnapshot(at)) {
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

// A tap on the invitation starts a focus that runs to the second and ends by itself; cancelling takes two
// taps, and the done card is dismissed with one. The card stays up through all of it, night included.
func TestJarvisFocusRuns(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	focusStop()
	t.Cleanup(focusStop)
	at := time.Date(2026, 12, 6, 14, 0, 0, 0, time.Local)
	if ph, _ := focusAt(at); ph != focusNone {
		t.Fatal("a focus with none started")
	}
	focusStart(at, focusDefault)
	if ph, left := focusAt(at.Add(time.Minute)); ph != focusRunning || left != focusDefault-time.Minute {
		t.Errorf("a minute in: phase %v, left %v", ph, left)
	}
	if !focusCardOn(at.Add(time.Minute)) {
		t.Error("the focus card was not up while it ran")
	}
	if got := focusClock(focusDefault - 23*time.Second); got != "24:37" {
		t.Errorf("clock reads %q, want 24:37", got)
	}
	if got := focusClock(500 * time.Millisecond); got != "0:01" {
		t.Errorf("clock reads %q, want 0:01 (never 0:00 while running)", got)
	}
	focusTap(at)
	if ph, _ := focusAt(at); ph != focusRunning || !focusArmed(at) {
		t.Error("the first tap should only ask for a second one")
	}
	focusTap(at.Add(focusArmFor + time.Second)) // too late: asks again
	if ph, _ := focusAt(at); ph != focusRunning {
		t.Error("a late second tap cancelled")
	}
	focusTap(at.Add(focusArmFor + 2*time.Second))
	if ph, _ := focusAt(at); ph != focusNone {
		t.Error("two taps in time did not cancel")
	}
	focusStart(at, focusDefault)
	end := at.Add(focusDefault)
	if ph, _ := focusAt(end.Add(time.Second)); ph != focusDone {
		t.Error("the focus did not end by itself")
	}
	focusTap(end.Add(time.Second))
	if ph, _ := focusAt(end.Add(time.Second)); ph != focusNone {
		t.Error("a tap did not dismiss the done card")
	}
	focusStart(at, focusDefault)
	if ph, _ := focusAt(end.Add(focusDoneFor + time.Second)); ph != focusNone {
		t.Error("the done card never went away")
	}
}

// The Focus card draws something other than the clock and the agenda, in each of its three states.
func TestJarvisFocusDraws(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	previewFont(t)
	if err := config.Set().Screen().ClockStyle(styleFaceClock); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = config.Set().Screen().ClockStyle(""); focusStop() })
	cardFlip.Store(0)
	t.Cleanup(func() { cardFlip.Store(0) })
	render := func(now time.Time) *image.RGBA {
		img := image.NewRGBA(image.Rect(0, 0, showWide, showHigh))
		newRenderer(img).draw(scene{now: now, phase: "idle", jarvis: cardSnapshot(now)})
		return img
	}
	at := time.Date(2026, 12, 6, 14, 0, 0, 0, time.Local)
	clockAt := at
	for cardSlot(clockAt) != 0 {
		clockAt = clockAt.Add(cardEvery)
	}
	clock := render(clockAt)
	imgs := map[string]*image.RGBA{}
	focusStop()
	focusStart(clockAt, focusDefault)
	imgs["rodando"] = render(clockAt.Add(7*time.Minute + 3*time.Second)) // slot 0 or not, the focus holds the card
	imgs["concluido"] = render(clockAt.Add(focusDefault + 3*time.Second))
	for name, img := range imgs {
		if bytes.Equal(img.Pix, clock.Pix) {
			t.Errorf("%s: drew the clock", name)
		}
		if dir := os.Getenv("SHOW_PREVIEW"); dir != "" {
			if f, err := os.Create(filepath.Join(dir, "jarvis-foco-"+name+".png")); err == nil {
				_ = png.Encode(f, img)
				f.Close()
			}
		}
	}
}

// The Focus card never comes up on its own; the voice asks for it, with a length, and can stop it.
func TestJarvisFocusOnlyWhenAsked(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	focusStop()
	t.Cleanup(focusStop)
	at := time.Date(2026, 12, 6, 14, 0, 0, 0, time.Local)
	for i := 0; i < 16; i++ {
		if focusCardOn(at.Add(time.Duration(i) * cardEvery)) {
			t.Fatal("the focus card came up unasked")
		}
	}
	d := &Display{}
	if got := d.focusAsked(0); got != "no focus was running" {
		t.Errorf("stopping none said %q", got)
	}
	d.focusAsked(50)
	now := time.Now()
	if ph, left := focusAt(now); ph != focusRunning || left < 49*time.Minute || left > 50*time.Minute {
		t.Errorf("asked for 50 minutes: phase %v, left %v", ph, left)
	}
	if !focusCardOn(now) {
		t.Error("the focus card was not up after asking")
	}
	d.focusAsked(0)
	if focusCardOn(time.Now()) {
		t.Error("the focus card stayed up after stop")
	}
}
