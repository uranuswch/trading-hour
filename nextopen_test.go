package tradinghour

import (
	"testing"
	"time"
)

func TestNextOpenWhenClosed(t *testing.T) {
	ny := mustNY(t)
	// Sat 10:00 NY - next open is Sun 20:00 (overnight).
	got, err := NextOpen(time.Date(2026, 3, 7, 10, 0, 0, 0, ny).Unix(), MarketNASDAQ)
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 3, 8, 20, 0, 0, 0, ny)
	if !got.Equal(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestNextOpenWhenOpen(t *testing.T) {
	ny := mustNY(t)
	// Mon 11:00 is in regular (09:30-16:00). Next open phase is postmarket 16:00.
	got, err := NextOpen(time.Date(2026, 3, 2, 11, 0, 0, 0, ny).Unix(), MarketNASDAQ)
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 3, 2, 16, 0, 0, 0, ny)
	if !got.Equal(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestNextOpenSkipsHoliday(t *testing.T) {
	ny := mustNY(t)
	// Christmas 2026 is Fri (after the 2026-12-06 Nasdaq 23/5 cutover).
	// NextOpen on Christmas should skip to Sunday 21:00 (Dec 27).
	got, _ := NextOpen(time.Date(2026, 12, 25, 10, 0, 0, 0, ny).Unix(), MarketNASDAQ)
	want := time.Date(2026, 12, 27, 21, 0, 0, 0, ny)
	if !got.Equal(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestNASDAQ23x5NextOpenClose(t *testing.T) {
	ny := mustNY(t)
	cases := []struct {
		name      string
		at        time.Time
		wantOpen  time.Time
		wantClose time.Time
	}{
		{
			name:      "cutover Sunday 20:00 closed until 21:00",
			at:        time.Date(2026, 12, 6, 20, 0, 0, 0, ny),
			wantOpen:  time.Date(2026, 12, 6, 21, 0, 0, 0, ny),
			wantClose: time.Date(2026, 12, 7, 3, 55, 0, 0, ny),
		},
		{
			name:      "Mon 03:55 transition pause before premarket",
			at:        time.Date(2026, 12, 7, 3, 55, 0, 0, ny),
			wantOpen:  time.Date(2026, 12, 7, 4, 0, 0, 0, ny),
			wantClose: time.Date(2026, 12, 7, 9, 30, 0, 0, ny),
		},
		{
			name:      "Mon 20:00 daily maintenance pause",
			at:        time.Date(2026, 12, 7, 20, 0, 0, 0, ny),
			wantOpen:  time.Date(2026, 12, 7, 21, 0, 0, 0, ny),
			wantClose: time.Date(2026, 12, 8, 3, 55, 0, 0, ny),
		},
		{
			name:      "Mon 21:00 overnight start",
			at:        time.Date(2026, 12, 7, 21, 0, 0, 0, ny),
			wantOpen:  time.Date(2026, 12, 8, 4, 0, 0, 0, ny),
			wantClose: time.Date(2026, 12, 8, 3, 55, 0, 0, ny),
		},
		{
			name:      "Christmas 2027 observed Fri skips to Sun 21:00",
			at:        time.Date(2027, 12, 24, 10, 0, 0, 0, ny),
			wantOpen:  time.Date(2027, 12, 26, 21, 0, 0, 0, ny),
			wantClose: time.Date(2027, 12, 27, 3, 55, 0, 0, ny),
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			gotOpen, err := NextOpen(c.at.Unix(), MarketNASDAQ)
			if err != nil {
				t.Fatalf("NextOpen: %v", err)
			}
			if !gotOpen.Equal(c.wantOpen) {
				t.Errorf("NextOpen = %v, want %v", gotOpen, c.wantOpen)
			}
			gotClose, err := NextClose(c.at.Unix(), MarketNASDAQ)
			if err != nil {
				t.Fatalf("NextClose: %v", err)
			}
			if !gotClose.Equal(c.wantClose) {
				t.Errorf("NextClose = %v, want %v", gotClose, c.wantClose)
			}
		})
	}
}

func TestNextCloseWhenOpen(t *testing.T) {
	ny := mustNY(t)
	// Mon 11:00 - inside regular (09:30-16:00). NextClose = 16:00.
	got, err := NextClose(time.Date(2026, 3, 2, 11, 0, 0, 0, ny).Unix(), MarketNASDAQ)
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 3, 2, 16, 0, 0, 0, ny)
	if !got.Equal(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestNextCloseWhenClosed(t *testing.T) {
	ny := mustNY(t)
	// Sat 10:00 - market closed. NextClose = end of Sun overnight = Mon 04:00.
	got, _ := NextClose(time.Date(2026, 3, 7, 10, 0, 0, 0, ny).Unix(), MarketNASDAQ)
	want := time.Date(2026, 3, 9, 4, 0, 0, 0, ny)
	if !got.Equal(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
