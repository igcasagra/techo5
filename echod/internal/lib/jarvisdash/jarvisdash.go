// Package jarvisdash reads the Jarvis server's /api/dash: a small JSON of what the home screen's cards
// show (today's agenda, for now). It asks the same address and token the Realtime voice uses for the
// Jarvis MCP route, in the background and no more than once a minute, so the screen never waits on the
// network: it draws the last answer it has, and says so when that answer is old or never came.
package jarvisdash

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/lib/hass"
)

const (
	every     = time.Minute      // between answers
	retryIn   = 20 * time.Second // after one that failed
	notSetIn  = 30 * time.Second // between looks for an address and a token
	within    = 10 * time.Second // how long one request may take
	maxAnswer = 64 << 10         // the server's answer is under a kilobyte; this is plenty
	// StaleAfter is how old the last answer may be and still be drawn as current.
	StaleAfter = 5 * time.Minute
)

// Event is one appointment, its times as "HH:MM".
type Event struct {
	Start  string `json:"inicio"`
	End    string `json:"fim"`
	Title  string `json:"titulo"`
	Place  string `json:"local"`
	Online bool   `json:"online"`
}

// Agenda is the rest of today's appointments, as the server has them.
type Agenda struct {
	Date    string   `json:"data"`
	Today   int      `json:"total_hoje"` // all of today's, drawn or not
	Items   []Event  `json:"itens"`      // those still to come or going on, at most five
	AllDay  []string `json:"dia_inteiro"`
	Next    *Event   `json:"proximo"`
	Failure string   `json:"erro"`
}

// Snapshot is the last answer.
type Snapshot struct {
	Configured bool      // an address and a token are set: otherwise there is nothing to ask
	OK         bool      // the last answer came
	At         time.Time // when it came
	Agenda     Agenda
}

// Fresh is whether the snapshot is a recent, whole answer for the agenda.
func (s Snapshot) Fresh(now time.Time) bool {
	return s.OK && s.Agenda.Failure == "" && now.Sub(s.At) < StaleAfter && now.Sub(s.At) > -StaleAfter
}

var (
	once sync.Once
	mu   sync.Mutex
	last Snapshot
)

// Get is the last answer. The first call starts asking.
func Get() Snapshot {
	once.Do(func() { go loop() })
	mu.Lock()
	defer mu.Unlock()
	return last
}

func loop() {
	for {
		addr, token := strings.TrimRight(hass.Get().Address(), "/"), config.Get().Realtime.MCPToken
		wait := notSetIn
		if addr != "" && token != "" {
			ctx, cancel := context.WithTimeout(context.Background(), within)
			ag, err := fetch(ctx, http.DefaultClient, addr+"/api/dash", token)
			cancel()
			mu.Lock()
			last.Configured = true
			if err == nil {
				last.OK, last.At, last.Agenda = true, time.Now(), ag
				wait = every
			} else {
				last.OK = false // the old agenda stays for Fresh to judge by its age
				wait = retryIn
			}
			mu.Unlock()
		} else {
			mu.Lock()
			last.Configured = false
			mu.Unlock()
		}
		time.Sleep(wait)
	}
}

// fetch asks the server once. The token goes to the address given and never on to one a redirect names.
func fetch(ctx context.Context, c *http.Client, url, token string) (Agenda, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Agenda{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	cc := *c
	cc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := cc.Do(req)
	if err != nil {
		return Agenda{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Agenda{}, fmt.Errorf("jarvis dash: status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxAnswer+1))
	if err != nil {
		return Agenda{}, err
	}
	if len(body) > maxAnswer {
		return Agenda{}, errors.New("jarvis dash: answer too long")
	}
	var out struct {
		Agenda *Agenda `json:"agenda"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return Agenda{}, err
	}
	if out.Agenda == nil {
		return Agenda{}, errors.New("jarvis dash: no agenda in the answer")
	}
	return *out.Agenda, nil
}
