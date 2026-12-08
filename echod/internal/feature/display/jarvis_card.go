//go:build !dot && !spot

package display

import (
	"sync/atomic"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/lib/jarvisdash"
)

// The Jarvis agenda card: on the Face clock, while the screen is at rest, the home screen turns between
// the clock and today's agenda from the Jarvis server (lib/jarvisdash), cardEvery each. A tap on the card
// goes back to the clock; a tap on the clock is what it always was.

// cardEvery is how long the clock, then the card, stays up.
const cardEvery = 18 * time.Second

// cardFlip turns the rhythm over by one: a tap on the card shows the clock for the rest of its turn.
var cardFlip atomic.Int64

// cardSlot is where the rhythm stands at now: 0 and 2 the clock, 1 the agenda, 3 the Focus invitation.
func cardSlot(now time.Time) int64 {
	return (now.Unix()/int64(cardEvery/time.Second) + cardFlip.Load()) % 4
}

// jarvisCardOn is whether the agenda card, not the clock, is what the home screen shows at now. Never at
// night, where the clock sleeps with the face, and never without an address and a token for the server.
func jarvisCardOn(now time.Time, j jarvisdash.Snapshot) bool {
	if !j.Configured || nightNow(now) {
		return false
	}
	return cardSlot(now) == 1
}

// focusCardOn is whether the Focus card is up: always while a focus runs or has just ended, else in its
// turn of the rhythm (never at night).
func focusCardOn(now time.Time) bool {
	if ph, _ := focusAt(now); ph != focusNone {
		return true
	}
	return !nightNow(now) && cardSlot(now) == 3
}

// jarvisCardTap puts the clock back when a tap lands on the card, and says whether it did.
func (d *Display) jarvisCardTap(now time.Time) bool {
	if clockStyle() != styleFaceClock {
		return false
	}
	if focusCardOn(now) {
		if ph, _ := focusAt(now); ph == focusNone {
			focusStart(now) // the invitation: a tap starts the focus
		} else {
			focusTap(now)
		}
		d.wake()
		return true
	}
	if !jarvisCardOn(now, jarvisdash.Get()) {
		return false
	}
	cardFlip.Add(1)
	d.wake()
	return true
}
