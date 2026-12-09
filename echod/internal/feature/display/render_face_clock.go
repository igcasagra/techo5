//go:build !dot && !spot

package display

import (
	"image"
	"math"
)

// faceClockStyle is the Face clock style: the assistant's face on the left, at ease, and the time with
// the date beside it on the right. At night the face sleeps; a mood asked for (face_mood.go) shows on
// it for a while, whatever the hour.
func (r *renderer) faceClockStyle(s scene, box image.Rectangle) {
	if focusCardOn(s.now) {
		r.jarvisFocusCard(s, box) // fork: the Focus countdown (jarvis_focus.go)
		return
	}
	if jarvisCardOn(s.now, s.jarvis) {
		r.jarvisAgendaCard(s, box) // fork: today's agenda, in turn with the clock (jarvis_card.go)
		return
	}
	phase := faceClockPhase(s)
	v := &eqView{style: "face", phase: phase, night: nightNow(s.now), quiet: true}
	split := box.Min.X + box.Dx()*44/100
	drawFace(r.dst, image.Rect(box.Min.X, box.Min.Y, split, box.Max.Y), v, s.now, walnut)

	left := split + r.s(20)
	room := box.Max.X - left
	hm, ampm := clockHM(s.now), clockSuffix(s.now)
	aw := 0
	if ampm != "" {
		aw = r.width(r.ampm, ampm) + r.s(12)
	}
	const ref = 200
	f := r.styleFace(true, ref)
	date := r.s(48) // the date's line under the time
	dollar := 0     // fork: the dollar's line under the date, when there is a quote (jarvis_dollar.go)
	if dollarShown(s) {
		dollar = r.s(dollarLineHeight)
	}
	scale := math.Min(float64(room-aw)*0.96/float64(r.width(f, hm)), float64(box.Dy()-date-dollar)*0.5/float64(capHeight(f)))
	f = r.styleFace(true, int(ref*scale))
	w, h := r.width(f, hm), capHeight(f)
	top := box.Min.Y + (box.Dy()-h-date-dollar)/2
	base := top + h
	r.text(f, hm, left, base, cream)
	if ampm != "" {
		r.text(r.ampm, ampm, left+w+r.s(12), base-h+capHeight(r.ampm), r.ampmInk())
	}
	// The whole time opens the calendar, as the date does under the classic face.
	r.setDateAt(image.Rect(left, top, left+w+aw, base))
	r.styleDateIn(r.small, s, left, base+date-r.s(8), -1, room)
	if dollar > 0 {
		r.jarvisDollarLine(s.jarvis.Dollar, left, base+date-r.s(8)+dollar, room)
	}
}

// faceClockPhase is the look the face wears on the clock: the mood asked for, else asleep at night,
// else at ease.
func faceClockPhase(s scene) string {
	if m := faceMoodNow(s.now); m != "" {
		return m
	}
	if nightNow(s.now) {
		return "sleepy"
	}
	return "idle"
}
