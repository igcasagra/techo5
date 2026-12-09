//go:build !dot && !spot

package display

import (
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/HuskerMinion/techo5/echod/internal/lib/jarvisdash"
)

// The dollar line: on the Face clock, a small line under the date with the day's US dollar in reais and
// its change since the last close, from the Jarvis server (lib/jarvisdash), which refreshes the quote on
// its own every half hour. It is drawn only with a recent, whole quote and never at night; with the
// server out of reach it is simply not there, rather than show a rate that may be hours old.

// dollarLineHeight is the room the line takes under the date, in screen units.
const dollarLineHeight = 46

// dollarShown is whether the dollar line is on the clock at now.
func dollarShown(s scene) bool {
	return s.jarvis.DollarFresh(s.now) && !nightNow(s.now)
}

// dollarParts is the quote as it is written in Brazil, split in the price and the change:
// "Dólar R$ 5,70" and "+0,16%". The change is empty when the source gave none.
func dollarParts(d jarvisdash.Dollar) (price, change string) {
	price = "Dólar R$ " + commaFixed(d.Value)
	if d.VarPct == nil {
		return price, ""
	}
	v := *d.VarPct
	sign := ""
	switch rv := math.Round(v*100) / 100; {
	case rv > 0:
		sign = "+"
	case rv < 0:
		sign = "-"
	}
	return price, sign + commaFixed(math.Abs(v)) + "%"
}

// commaFixed is v with two decimals and the decimal comma.
func commaFixed(v float64) string {
	return strings.Replace(strconv.FormatFloat(v, 'f', 2, 64), ".", ",", 1)
}

// The change's inks: green for a rise, red for a fall, the quiet gray when it has not moved.
var (
	dollarUp   = color.RGBA{0x5f, 0xc9, 0x6e, 0xff}
	dollarDown = color.RGBA{0xe5, 0x5c, 0x4f, 0xff}
)

// dollarInk is the ink of the change as dollarParts wrote it, by its sign.
func dollarInk(change string) color.Color {
	switch {
	case strings.HasPrefix(change, "+"):
		return dollarUp
	case strings.HasPrefix(change, "-"):
		return dollarDown
	}
	return dim
}

// jarvisDollarLine draws the dollar line at x on the baseline, within room.
func (r *renderer) jarvisDollarLine(d jarvisdash.Dollar, x, baseline, room int) {
	price, change := dollarParts(d)
	r.text(r.small, price, x, baseline, cream)
	if change != "" {
		cx := x + r.width(r.small, price) + r.s(16)
		if cx+r.width(r.small, change) <= x+room {
			r.text(r.small, change, cx, baseline, dollarInk(change))
		}
	}
}
