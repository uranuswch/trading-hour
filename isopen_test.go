package tradinghour

import (
	"testing"
	"time"
)

func mustNY(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestIsOpenNASDAQ(t *testing.T) {
	ny := mustNY(t)
	cases := []struct {
		name      string
		local     time.Time
		wantOpen  bool
		wantSess  Session
	}{
		{"Mon 04:00 premarket start", time.Date(2026, 3, 2, 4, 0, 0, 0, ny), true, SessionPreMarket},
		{"Mon 09:29 premarket end", time.Date(2026, 3, 2, 9, 29, 59, 0, ny), true, SessionPreMarket},
		{"Mon 09:30 regular start", time.Date(2026, 3, 2, 9, 30, 0, 0, ny), true, SessionRegular},
		{"Mon 12:00 regular", time.Date(2026, 3, 2, 12, 0, 0, 0, ny), true, SessionRegular},
		{"Mon 16:00 postmarket start", time.Date(2026, 3, 2, 16, 0, 0, 0, ny), true, SessionPostMarket},
		{"Mon 20:00 overnight start", time.Date(2026, 3, 2, 20, 0, 0, 0, ny), true, SessionOvernight},
		{"Tue 02:00 overnight (spillover)", time.Date(2026, 3, 3, 2, 0, 0, 0, ny), true, SessionOvernight},
		{"Tue 04:00 premarket start", time.Date(2026, 3, 3, 4, 0, 0, 0, ny), true, SessionPreMarket},
		{"Sat any time closed", time.Date(2026, 3, 7, 10, 0, 0, 0, ny), false, SessionClosed},
		{"Fri 21:00 NO overnight (BOAT Sun-Thu)", time.Date(2026, 3, 6, 21, 0, 0, 0, ny), false, SessionClosed},
		{"Sun 21:00 overnight", time.Date(2026, 3, 8, 21, 0, 0, 0, ny), true, SessionOvernight},
		{"Christmas Day closed", time.Date(2026, 12, 25, 11, 0, 0, 0, ny), false, SessionClosed},
		{"Black Friday 04:00 premarket", time.Date(2026, 11, 27, 4, 0, 0, 0, ny), true, SessionPreMarket},
		{"Black Friday 09:29:59 premarket", time.Date(2026, 11, 27, 9, 29, 59, 0, ny), true, SessionPreMarket},
		{"Black Friday 09:30 regular", time.Date(2026, 11, 27, 9, 30, 0, 0, ny), true, SessionRegular},
		{"Black Friday 12:59 regular (half-day)", time.Date(2026, 11, 27, 12, 59, 0, 0, ny), true, SessionRegular},
		{"Black Friday 13:00 postmarket (half-day)", time.Date(2026, 11, 27, 13, 0, 0, 0, ny), true, SessionPostMarket},
		{"Black Friday 17:00 closed (half-day)", time.Date(2026, 11, 27, 17, 0, 0, 0, ny), false, SessionClosed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			st, err := IsOpen(c.local.Unix(), MarketNASDAQ)
			if err != nil {
				t.Fatal(err)
			}
			if st.Open != c.wantOpen || st.Session != c.wantSess {
				t.Errorf("IsOpen = (%v, %v), want (%v, %v)", st.Open, st.Session, c.wantOpen, c.wantSess)
			}
			if st.Market != MarketNASDAQ {
				t.Errorf("Market = %v", st.Market)
			}
		})
	}
}

func TestIsOpenUnknownMarket(t *testing.T) {
	_, err := IsOpen(0, MarketType("BOGUS"))
	if err != ErrUnknownMarket {
		t.Errorf("err = %v", err)
	}
}

// NASDAQ BOAT overnight is anchored to the next trading day: it should run on
// a closed-holiday evening when the next day is normal, and it should NOT run
// on a normal evening when the next day is a closed holiday.
// Memorial Day 2026 (Mon 5/25) is the canonical case — closed-holiday on a
// weekday that has an overnight phase in the weekly schedule.
func TestIsOpenNASDAQHolidayOvernight(t *testing.T) {
	ny := mustNY(t)
	cases := []struct {
		name     string
		local    time.Time
		wantOpen bool
		wantSess Session
	}{
		{"Mon Memorial Day 10:00 still closed (day session)", time.Date(2026, 5, 25, 10, 0, 0, 0, ny), false, SessionClosed},
		{"Mon Memorial Day 19:59 just before overnight", time.Date(2026, 5, 25, 19, 59, 0, 0, ny), false, SessionClosed},
		{"Mon Memorial Day 20:00 overnight start", time.Date(2026, 5, 25, 20, 0, 0, 0, ny), true, SessionOvernight},
		{"Mon Memorial Day 23:30 overnight", time.Date(2026, 5, 25, 23, 30, 0, 0, ny), true, SessionOvernight},
		{"Tue post-Memorial-Day 02:00 overnight spillover", time.Date(2026, 5, 26, 2, 0, 0, 0, ny), true, SessionOvernight},
		{"Tue post-Memorial-Day 04:00 premarket start", time.Date(2026, 5, 26, 4, 0, 0, 0, ny), true, SessionPreMarket},
		{"Sun before Memorial Day 21:00 closed (Mon is holiday)", time.Date(2026, 5, 24, 21, 0, 0, 0, ny), false, SessionClosed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			st, err := IsOpen(c.local.Unix(), MarketNASDAQ)
			if err != nil {
				t.Fatal(err)
			}
			if st.Open != c.wantOpen || st.Session != c.wantSess {
				t.Errorf("IsOpen = (%v, %v), want (%v, %v)", st.Open, st.Session, c.wantOpen, c.wantSess)
			}
		})
	}
}

func TestIsOpenNASDAQ23x5(t *testing.T) {
	ny := mustNY(t)
	cases := []struct {
		name     string
		local    time.Time
		wantOpen bool
		wantSess Session
	}{
		// Pre-cutover retains historical BOAT 20:00-04:00 overnight.
		{"Thu before cutover 20:00 overnight", time.Date(2026, 12, 3, 20, 0, 0, 0, ny), true, SessionOvernight},
		{"Fri before cutover 20:00 closed", time.Date(2026, 12, 4, 20, 0, 0, 0, ny), false, SessionClosed},

		// Cutover Sunday 2026-12-06: overnight starts at 21:00 ET.
		{"Sun cutover 20:00 closed", time.Date(2026, 12, 6, 20, 0, 0, 0, ny), false, SessionClosed},
		{"Sun cutover 20:59:59 closed", time.Date(2026, 12, 6, 20, 59, 59, 0, ny), false, SessionClosed},
		{"Sun cutover 21:00 overnight", time.Date(2026, 12, 6, 21, 0, 0, 0, ny), true, SessionOvernight},

		// Regular 23/5 weekday with 20:00-21:00 maintenance pause and 03:55-04:00 transition pause.
		{"Mon 03:54:59 overnight spillover", time.Date(2026, 12, 7, 3, 54, 59, 0, ny), true, SessionOvernight},
		{"Mon 03:55:00 overnight close pause", time.Date(2026, 12, 7, 3, 55, 0, 0, ny), false, SessionClosed},
		{"Mon 03:59:59 pre-open pause", time.Date(2026, 12, 7, 3, 59, 59, 0, ny), false, SessionClosed},
		{"Mon 04:00 premarket", time.Date(2026, 12, 7, 4, 0, 0, 0, ny), true, SessionPreMarket},
		{"Mon 09:30 regular", time.Date(2026, 12, 7, 9, 30, 0, 0, ny), true, SessionRegular},
		{"Mon 16:00 postmarket", time.Date(2026, 12, 7, 16, 0, 0, 0, ny), true, SessionPostMarket},
		{"Mon 19:59:59 postmarket", time.Date(2026, 12, 7, 19, 59, 59, 0, ny), true, SessionPostMarket},
		{"Mon 20:00 daily pause start", time.Date(2026, 12, 7, 20, 0, 0, 0, ny), false, SessionClosed},
		{"Mon 20:30 daily pause mid", time.Date(2026, 12, 7, 20, 30, 0, 0, ny), false, SessionClosed},
		{"Mon 20:59:59 daily pause end", time.Date(2026, 12, 7, 20, 59, 59, 0, ny), false, SessionClosed},
		{"Mon 21:00 overnight start", time.Date(2026, 12, 7, 21, 0, 0, 0, ny), true, SessionOvernight},
		{"Tue 02:00 overnight spillover", time.Date(2026, 12, 8, 2, 0, 0, 0, ny), true, SessionOvernight},
		{"Tue 03:54:59 overnight end-1s", time.Date(2026, 12, 8, 3, 54, 59, 0, ny), true, SessionOvernight},
		{"Tue 03:55:00 overnight end pause", time.Date(2026, 12, 8, 3, 55, 0, 0, ny), false, SessionClosed},
		{"Tue 04:00 premarket", time.Date(2026, 12, 8, 4, 0, 0, 0, ny), true, SessionPreMarket},
		{"Fri 20:00 closed", time.Date(2026, 12, 11, 20, 0, 0, 0, ny), false, SessionClosed},
		{"Fri 21:00 closed (no Fri overnight)", time.Date(2026, 12, 11, 21, 0, 0, 0, ny), false, SessionClosed},

		// 2027 holiday overnight anchoring under 23/5 (MLK Day Mon 2027-01-18).
		{"Sun before MLK 2027 21:00 closed", time.Date(2027, 1, 17, 21, 0, 0, 0, ny), false, SessionClosed},
		{"MLK 2027 10:00 closed", time.Date(2027, 1, 18, 10, 0, 0, 0, ny), false, SessionClosed},
		{"MLK 2027 20:59:59 closed", time.Date(2027, 1, 18, 20, 59, 59, 0, ny), false, SessionClosed},
		{"MLK 2027 21:00 overnight open", time.Date(2027, 1, 18, 21, 0, 0, 0, ny), true, SessionOvernight},
		{"Tue post-MLK 2027 02:00 overnight", time.Date(2027, 1, 19, 2, 0, 0, 0, ny), true, SessionOvernight},

		// 2027 Thanksgiving (Thu closed) -> Black Friday (Fri half-day).
		{"Thanksgiving 2027 21:00 overnight before Black Friday", time.Date(2027, 11, 25, 21, 0, 0, 0, ny), true, SessionOvernight},
		{"Black Friday 2027 04:00 premarket", time.Date(2027, 11, 26, 4, 0, 0, 0, ny), true, SessionPreMarket},
		{"Black Friday 2027 12:59 regular", time.Date(2027, 11, 26, 12, 59, 0, 0, ny), true, SessionRegular},
		{"Black Friday 2027 13:00 postmarket", time.Date(2027, 11, 26, 13, 0, 0, 0, ny), true, SessionPostMarket},
		{"Black Friday 2027 17:00 closed", time.Date(2027, 11, 26, 17, 0, 0, 0, ny), false, SessionClosed},

		// 2027 Christmas observed on Fri Dec 24: Thu evening overnight suppressed.
		{"Thu Dec 23 2027 21:00 closed (Fri holiday)", time.Date(2027, 12, 23, 21, 0, 0, 0, ny), false, SessionClosed},
		{"Fri Dec 24 2027 10:00 closed (Christmas obs.)", time.Date(2027, 12, 24, 10, 0, 0, 0, ny), false, SessionClosed},

		// 2027 DST spring-forward (Sun 2027-03-14).
		{"2027 DST Sun 20:59 closed", time.Date(2027, 3, 14, 20, 59, 0, 0, ny), false, SessionClosed},
		{"2027 DST Sun 21:00 overnight EDT", time.Date(2027, 3, 14, 21, 0, 0, 0, ny), true, SessionOvernight},
		{"2027 DST Mon 03:54:59 overnight EDT", time.Date(2027, 3, 15, 3, 54, 59, 0, ny), true, SessionOvernight},
		{"2027 DST Mon 03:55:00 transition pause EDT", time.Date(2027, 3, 15, 3, 55, 0, 0, ny), false, SessionClosed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			st, err := IsOpen(c.local.Unix(), MarketNASDAQ)
			if err != nil {
				t.Fatal(err)
			}
			if st.Open != c.wantOpen || st.Session != c.wantSess {
				t.Errorf("IsOpen = (%v, %v), want (%v, %v)", st.Open, st.Session, c.wantOpen, c.wantSess)
			}
		})
	}
}
