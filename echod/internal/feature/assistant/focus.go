package assistant

import (
	"errors"
	"fmt"
	"math"

	"github.com/HuskerMinion/techo5/echod/internal/lib/llm"
)

// focus starts a focus countdown of this many minutes on the screen (0 means stop the running one) and
// says what happened. Set by the display; without one the tools are not offered.
var focus func(minutes int) string

// SetFocus gives the assistant the display's Focus card (fork).
func SetFocus(fn func(minutes int) string) { focus = fn }

func focusTools() []tool {
	if focus == nil {
		return nil
	}
	return []tool{
		{llm.Tool{Name: "start_focus", Description: "Start a focus session (pomodoro): a quiet countdown shown large on this device's screen. Use it when the user asks for focus, foco or a pomodoro; 25 minutes if no length is said.",
			Parameters: object(map[string]any{"minutes": num("How long, in minutes; 25 if not said.")})},
			func(a map[string]any) (string, error) {
				m, ok := argNumber(a, "minutes")
				if !ok || m == 0 {
					m = 25
				}
				if m < 1 || m > 180 {
					return "", errors.New("minutes must be between 1 and 180")
				}
				n := int(math.Round(m))
				return focus(n) + fmt.Sprintf(" (%d min)", n), nil
			}},
		{llm.Tool{Name: "stop_focus", Description: "Stop the focus session (pomodoro) counting down on this device's screen.",
			Parameters: object(map[string]any{})},
			func(map[string]any) (string, error) { return focus(0), nil }},
	}
}
