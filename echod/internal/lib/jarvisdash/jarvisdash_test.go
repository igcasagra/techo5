package jarvisdash

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const answer = `{"agenda":{"data":"2026-12-06","total_hoje":2,"itens":[{"inicio":"20:00","fim":"21:00","titulo":"Scan Greenbone - Coprel","local":"","online":false,"conta":"viaconnect"}],"dia_inteiro":[],"proximo":null},"glpi":{"abertos":4},"dolar":{"valor":5.6975,"var_pct":0.16,"fonte":"yahoo","atualizado":"10:03","idade_s":10,"desatualizado":false},"atualizado":"2026-12-06 18:55:46"}`

func TestFetch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(answer))
	}))
	defer srv.Close()
	ag, dol, err := fetch(context.Background(), srv.Client(), srv.URL, "tok")
	if err != nil {
		t.Fatal(err)
	}
	if ag.Today != 2 || len(ag.Items) != 1 || ag.Items[0].Start != "20:00" || ag.Items[0].Title != "Scan Greenbone - Coprel" || ag.Next != nil {
		t.Errorf("agenda = %+v", ag)
	}
	if dol.Value != 5.6975 || dol.VarPct == nil || *dol.VarPct != 0.16 || dol.Stale || dol.Failure != "" {
		t.Errorf("dollar = %+v", dol)
	}
	if _, _, err := fetch(context.Background(), srv.Client(), srv.URL, "wrong"); err == nil {
		t.Error("a refused token was taken as an answer")
	}
}

// An older server has no "dolar": the agenda still comes, and the dollar is simply never fit to draw.
func TestFetchWithoutDollar(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"agenda":{"data":"2026-12-06","total_hoje":0,"itens":[]}}`))
	}))
	defer srv.Close()
	ag, dol, err := fetch(context.Background(), srv.Client(), srv.URL, "tok")
	if err != nil || ag.Date == "" {
		t.Fatalf("agenda = %+v, err = %v", ag, err)
	}
	if (Snapshot{OK: true, At: time.Now(), Dollar: dol}).DollarFresh(time.Now()) {
		t.Error("an absent dollar was taken as a quote")
	}
}

func TestDollarFresh(t *testing.T) {
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.Local)
	ok := Dollar{Value: 5.69}
	for name, c := range map[string]struct {
		s    Snapshot
		want bool
	}{
		"good":          {Snapshot{OK: true, At: now.Add(-time.Minute), Dollar: ok}, true},
		"old answer":    {Snapshot{OK: true, At: now.Add(-10 * time.Minute), Dollar: ok}, false},
		"server down":   {Snapshot{OK: false, At: now, Dollar: ok}, false},
		"stale quote":   {Snapshot{OK: true, At: now, Dollar: Dollar{Value: 5.69, Stale: true}}, false},
		"error section": {Snapshot{OK: true, At: now, Dollar: Dollar{Failure: "sem cotação ainda"}}, false},
		"zero":          {Snapshot{OK: true, At: now}, false},
	} {
		if got := c.s.DollarFresh(now); got != c.want {
			t.Errorf("%s: DollarFresh = %v, want %v", name, got, c.want)
		}
	}
}

func TestFetchBadAnswers(t *testing.T) {
	for name, body := range map[string]string{"not json": "oops", "no agenda": `{"glpi":{}}`} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(body)) }))
		if _, _, err := fetch(context.Background(), srv.Client(), srv.URL, "tok"); err == nil {
			t.Errorf("%s: no error", name)
		}
		srv.Close()
	}
}

func TestFetchDoesNotFollowRedirects(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("the redirect was followed, with the token")
	}))
	defer other.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, other.URL, http.StatusFound) }))
	defer srv.Close()
	if _, _, err := fetch(context.Background(), srv.Client(), srv.URL, "tok"); err == nil {
		t.Error("a redirect was taken as an answer")
	}
}

func TestFresh(t *testing.T) {
	now := time.Date(2026, 12, 6, 19, 0, 0, 0, time.Local)
	for _, c := range []struct {
		s    Snapshot
		want bool
	}{
		{Snapshot{OK: true, At: now.Add(-time.Minute)}, true},
		{Snapshot{OK: true, At: now.Add(-10 * time.Minute)}, false},
		{Snapshot{OK: false, At: now}, false},
		{Snapshot{OK: true, At: now, Agenda: Agenda{Failure: "x"}}, false},
		{Snapshot{}, false},
	} {
		if got := c.s.Fresh(now); got != c.want {
			t.Errorf("%+v fresh = %v, want %v", c.s, got, c.want)
		}
	}
}
