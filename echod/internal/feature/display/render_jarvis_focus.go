//go:build !dot && !spot

package display

import (
	"image"
	"math"
)

// jarvisFocusCard is the Focus countdown in the clock's place: a ring that empties on the left, the time
// large on the right with a line under it saying what a tap does. Before a focus it is the invitation,
// with the full length; when one ends it says so, the ring blinking.
func (r *renderer) jarvisFocusCard(s scene, box image.Rectangle) {
	r.setDateAt(image.Rectangle{}) // the date is not on the screen: a tap here is not a tap on the calendar
	ph, left := focusAt(s.now)

	var big, label, hint string
	frac := 1.0
	switch ph {
	case focusRunning:
		big, label = focusClock(left), "Foco"
		frac = float64(left) / float64(focusLen)
		hint = "Toque para cancelar"
		if focusArmed(s.now) {
			hint = "Toque de novo para cancelar"
		}
	case focusDone:
		big, label, hint = "0:00", "Foco concluído", "Toque para fechar"
		if s.now.Unix()%2 == 0 {
			frac = 0 // the ring blinks, full then empty
		}
	default:
		big, label, hint = focusClock(focusLen), "Foco", "Toque para iniciar"
	}

	split := box.Min.X + box.Dx()*40/100
	rad := float64(min(split-box.Min.X, box.Dy()))/2 - float64(r.s(36))
	r.timerArc(float64(box.Min.X)+float64(split-box.Min.X)/2, float64(box.Min.Y)+float64(box.Dy())/2, rad, float64(r.s(22)), frac)

	left0, right := split+r.s(10), box.Max.X-r.s(40)
	room := right - left0
	head := r.styleFace(true, 48)
	r.text(head, r.clipTo(head, label, room), left0, box.Min.Y+r.s(84), r.ampmInk())

	const ref = 200
	f := r.styleFace(true, ref)
	scale := math.Min(float64(room)*0.96/float64(r.width(f, big)), float64(box.Dy())*0.42/float64(capHeight(f)))
	f = r.styleFace(true, int(ref*scale))
	h := capHeight(f)
	base := box.Min.Y + (box.Dy()+h)/2
	r.text(f, big, left0, base, cream)

	small := r.styleFace(false, 40)
	r.text(small, r.clipTo(small, hint, room), left0, base+r.s(70), dim)
}
