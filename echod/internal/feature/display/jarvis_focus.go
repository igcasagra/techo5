//go:build !dot && !spot

package display

import (
	"sync/atomic"
	"time"
)

// The Focus card: a countdown that runs here, on the device, with no call to the Jarvis server. It shows
// only when asked (the voice tool start_focus, feature/assistant/focus.go): from then until it ends the
// Face clock's home screen stays on the countdown, night or not. Cancelling by touch takes two taps, so a
// stray finger does not end it; "stop_focus" ends it at once. When it runs out the card says so for
// focusDoneFor, then the clock returns.

const (
	focusDefault = 25 * time.Minute
	focusDoneFor = 2 * time.Minute
	focusArmFor  = 4 * time.Second // after the first tap, how long a second tap cancels
)

var (
	focusEnd   atomic.Int64 // unix nanoseconds the focus ends at; 0 when there is none
	focusTotal atomic.Int64 // its whole length, for the ring
	focusArm   atomic.Int64 // unix nanoseconds until which a second tap cancels; 0 when not armed
)

type focusPhase int

const (
	focusNone focusPhase = iota
	focusRunning
	focusDone
)

// focusAt is the focus's state at now, and the time left while it runs. A focus whose done card has
// been up long enough is cleared on the way.
func focusAt(now time.Time) (focusPhase, time.Duration) {
	end := focusEnd.Load()
	if end == 0 {
		return focusNone, 0
	}
	left := time.Duration(end - now.UnixNano())
	switch {
	case left > 0:
		return focusRunning, left
	case -left < focusDoneFor:
		return focusDone, 0
	}
	focusEnd.Store(0)
	focusArm.Store(0)
	return focusNone, 0
}

// focusStart begins a focus of length d at now.
func focusStart(now time.Time, d time.Duration) {
	focusArm.Store(0)
	focusTotal.Store(int64(d))
	focusEnd.Store(now.Add(d).UnixNano())
}

// focusStop ends the focus, running or done.
func focusStop() {
	focusArm.Store(0)
	focusEnd.Store(0)
}

// focusArmed is whether a second tap now cancels the running focus.
func focusArmed(now time.Time) bool { return now.UnixNano() < focusArm.Load() }

// focusTap takes a tap on the focus card: it asks for a second tap while running, cancels on the second,
// and dismisses the done card.
func focusTap(now time.Time) {
	switch ph, _ := focusAt(now); ph {
	case focusRunning:
		if focusArmed(now) {
			focusStop()
			return
		}
		focusArm.Store(now.Add(focusArmFor).UnixNano())
	case focusDone:
		focusStop()
	}
}

// focusClock writes a duration as m:ss, rounded up to the second so the card never shows 0:00 while it runs.
func focusClock(left time.Duration) string {
	s := int((left + time.Second - 1) / time.Second)
	return itoa(s/60) + ":" + string(rune('0'+s%60/10)) + string(rune('0'+s%10))
}

// focusAsked is the voice assistant's start_focus (minutes > 0) or stop_focus (0): it says what happened.
func (d *Display) focusAsked(minutes int) string {
	defer d.wake()
	now := time.Now()
	if minutes <= 0 {
		if ph, _ := focusAt(now); ph == focusNone {
			return "no focus was running"
		}
		focusStop()
		return "the focus stopped"
	}
	focusStart(now, time.Duration(minutes)*time.Minute)
	return "the focus is counting down on the screen"
}
