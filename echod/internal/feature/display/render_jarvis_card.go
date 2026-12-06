//go:build !dot && !spot

package display

import (
	"image"
	"image/color"

	"github.com/HuskerMinion/techo5/echod/internal/lib/locale"
)

const cardRows = 3 // appointments drawn at once: big enough to read from across the room

// jarvisAgendaCard is today's agenda from the Jarvis server, in the clock's place: the day on top, then
// the appointments still to come, each with its time large and its name beside it. With the server out
// of reach it says so, rather than show an agenda that may be a day old.
func (r *renderer) jarvisAgendaCard(s scene, box image.Rectangle) {
	r.setDateAt(image.Rectangle{}) // the date is not on the screen: a tap here is not a tap on the calendar
	left, right := box.Min.X+r.s(40), box.Max.X-r.s(40)
	head := r.styleFace(true, 40)
	r.text(head, r.clipTo(head, "Agenda · "+locale.ShortDate(s.now, screenLang()), right-left), left, box.Min.Y+r.s(64), dim)

	if !s.jarvis.Fresh(s.now) {
		r.cardMessage(box, "Sem dados", dim)
		return
	}
	ag := s.jarvis.Agenda
	if len(ag.Items) == 0 {
		msg := "Sem compromissos hoje"
		if len(ag.AllDay) > 0 {
			msg = ag.AllDay[0]
		}
		r.cardMessage(box, msg, cream)
		return
	}
	timeFace, nameFace := r.styleFace(true, 72), r.styleFace(false, 48)
	col := r.width(timeFace, "00:00") + r.s(28)
	top := box.Min.Y + r.s(100)
	row := (box.Max.Y - top - r.s(30)) / cardRows
	shown := min(len(ag.Items), cardRows)
	for i := 0; i < shown; i++ {
		e := ag.Items[i]
		base := top + row*i + row*6/10
		r.text(timeFace, e.Start, left, base, r.ampmInk())
		r.text(nameFace, r.clipTo(nameFace, e.Title, right-left-col), left+col, base-(capHeight(timeFace)-capHeight(nameFace))/2, cream)
	}
	if more := ag.Today - shown; more > 0 {
		small := r.styleFace(false, 36)
		text := "+" + itoa(more) + " mais"
		r.text(small, text, right-r.width(small, text), box.Max.Y-r.s(24), dim)
	}
}

// cardMessage is one line, large, in the middle of the card.
func (r *renderer) cardMessage(box image.Rectangle, text string, ink color.Color) {
	f := r.styleFace(true, 64)
	text = r.clipTo(f, text, box.Dx()-r.s(80))
	r.text(f, text, box.Min.X+(box.Dx()-r.width(f, text))/2, box.Min.Y+box.Dy()/2+capHeight(f)/2, ink)
}
