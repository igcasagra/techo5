//go:build !dot && !spot

package display

import (
	"sync"
	"time"

	esphome "github.com/ygelfand/go-esphome-device"
)

// Fork: the Face turn style's extra expressions (sleepy, alert, confused, happy), shown on demand.
// The "Face preview" select shows one for faceMoodFor over the clock, so the looks can be seen on the
// device before anything else drives them. It only has an effect while the Turn screen is Face.

const faceMoodFor = 20 * time.Second

var faceMoodOptions = []string{"Off", "Sleepy", "Alert", "Confused", "Happy"}

var faceMoodPhases = map[string]string{"Sleepy": "sleepy", "Alert": "alert", "Confused": "confused", "Happy": "happy"}

var faceMoodState struct {
	mu    sync.Mutex
	phase string
	until time.Time
}

// faceMoodSel is the Home Assistant / ESPHome select that shows an expression.
var faceMoodSel *esphome.Select

// faceMoodPhase is whether phase is one of the extra expressions.
func faceMoodPhase(phase string) bool {
	switch phase {
	case "sleepy", "alert", "confused", "happy":
		return true
	}
	return false
}

// faceMoodNow is the expression being shown at now, or "".
func faceMoodNow(now time.Time) string {
	faceMoodState.mu.Lock()
	defer faceMoodState.mu.Unlock()
	if faceMoodState.phase == "" || !now.Before(faceMoodState.until) {
		return ""
	}
	return faceMoodState.phase
}

func faceMoodSelect(wake func()) *esphome.Select {
	s := &esphome.Select{
		Base: esphome.Base{
			ObjectID: "face_preview",
			Name:     "Face preview",
			Icon:     "mdi:emoticon-outline",
			Category: esphome.CategoryConfig,
		},
		Options: faceMoodOptions,
	}
	s.Set("Off")
	s.OnCommand = func(v string) {
		phase := faceMoodPhases[v]
		faceMoodState.mu.Lock()
		faceMoodState.phase, faceMoodState.until = phase, time.Now().Add(faceMoodFor)
		until := faceMoodState.until
		faceMoodState.mu.Unlock()
		if phase != "" {
			// Back to Off when it ends, unless another has been picked since.
			time.AfterFunc(faceMoodFor+200*time.Millisecond, func() {
				faceMoodState.mu.Lock()
				same := faceMoodState.until.Equal(until)
				faceMoodState.mu.Unlock()
				if same {
					s.Set("Off")
					wake()
				}
			})
		}
		wake()
	}
	return s
}
