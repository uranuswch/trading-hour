package tradinghour

import (
	"testing"
	"time"
)

// Round-trip: for every phase in a day's timeline, IsOpen at Start should
// return open with the phase's session, and IsOpen at End should return closed
// (or open-on-next-phase if phases are contiguous).
func TestTimelineIsOpenConsistency(t *testing.T) {
	markets := []struct {
		m    MarketType
		date time.Time
	}{
		// Use a known non-holiday Monday for each market.
		// 2026-03-02 is a Korean holiday (Samiljeol observed), so KRX uses 2026-03-09.
		{MarketNASDAQ, time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC)},
		{MarketHKEX, time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC)},
		{MarketChinaAShare, time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC)},
		{MarketTSE, time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC)},
		{MarketTWSE, time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC)},
		{MarketKRX, time.Date(2026, 3, 9, 0, 0, 0, 0, time.UTC)},
		{MarketKRX, time.Date(2026, 9, 14, 0, 0, 0, 0, time.UTC)},
	}
	for _, tc := range markets {
		m, d := tc.m, tc.date
		ds, err := Timeline(d, m)
		if err != nil {
			t.Fatalf("%s Timeline: %v", m, err)
		}
		for i, p := range ds.Phases {
			st, _ := IsOpen(p.Start.Unix(), m)
			if !st.Open || st.Session != p.Session {
				t.Errorf("%s phase[%d] start: got (%v, %v), want (true, %v)", m, i, st.Open, st.Session, p.Session)
			}
			// One nanosecond before End: still in this phase.
			st, _ = IsOpen(p.End.Add(-time.Nanosecond).Unix(), m)
			if !st.Open || st.Session != p.Session {
				t.Errorf("%s phase[%d] end-1ns: got (%v, %v), want (true, %v)", m, i, st.Open, st.Session, p.Session)
			}
		}
	}
}

// DST spring-forward: on 2026-03-08, NASDAQ clocks jump from 02:00 -> 03:00 EST -> EDT.
// IsOpen at 04:00 Sun EDT (overnight runs through Mon 04:00) and Mon 09:30 EDT should
// correctly reflect the post-DST offsets.
func TestNASDAQSpringForward(t *testing.T) {
	ny, _ := time.LoadLocation("America/New_York")
	mon := time.Date(2026, 3, 9, 9, 30, 0, 0, ny)
	st, _ := IsOpen(mon.Unix(), MarketNASDAQ)
	if !st.Open || st.Session != SessionRegular {
		t.Errorf("Mon 09:30 EDT: got (%v, %v), want (true, regular)", st.Open, st.Session)
	}
	// Sunday overnight ends Mon 04:00 EDT. At 03:59 EDT Mon, still overnight.
	at := time.Date(2026, 3, 9, 3, 59, 0, 0, ny)
	st, _ = IsOpen(at.Unix(), MarketNASDAQ)
	if !st.Open || st.Session != SessionOvernight {
		t.Errorf("Mon 03:59 EDT: got (%v, %v), want (true, overnight)", st.Open, st.Session)
	}
}

// DST fall-back: on 2026-11-01, NASDAQ clocks shift 02:00 EDT -> 01:00 EST.
func TestNASDAQFallBack(t *testing.T) {
	ny, _ := time.LoadLocation("America/New_York")
	mon := time.Date(2026, 11, 2, 9, 30, 0, 0, ny)
	st, _ := IsOpen(mon.Unix(), MarketNASDAQ)
	if !st.Open || st.Session != SessionRegular {
		t.Errorf("Mon 09:30 post-fallback: got (%v, %v)", st.Open, st.Session)
	}
}

func TestHolidays2027AllMarkets(t *testing.T) {
	cases := []struct {
		name        string
		market      MarketType
		date        string
		wantHoliday bool
		wantHalfDay bool
	}{
		{"NASDAQ New Year", MarketNASDAQ, "2027-01-01", true, false},
		{"NASDAQ Black Friday half-day", MarketNASDAQ, "2027-11-26", false, true},
		{"NASDAQ Christmas observed", MarketNASDAQ, "2027-12-24", true, false},
		{"Rates Juneteenth observed", MarketRates, "2027-06-18", true, false},
		{"Rates Black Friday half-day", MarketRates, "2027-11-26", false, true},
		{"CME Good Friday closed", MarketCME, "2027-03-26", true, false},
		{"CME Juneteenth half-day", MarketCME, "2027-06-18", false, true},
		{"CME Christmas observed closed", MarketCME, "2027-12-24", true, false},
		{"Metals Thanksgiving half-day", MarketMetals, "2027-11-25", false, true},
		{"ICE Good Friday closed", MarketICE, "2027-03-26", true, false},
		{"FX New Year closed", MarketFX, "2027-01-01", true, false},
		{"FXCMUKOil New Year closed", MarketFXCMUKOil, "2027-01-01", true, false},
		{"FXCMUSOil New Year closed", MarketFXCMUSOil, "2027-01-01", true, false},
		{"HKEX Lunar New Year Eve half-day", MarketHKEX, "2027-02-05", false, true},
		{"HKEX Lunar New Year closed", MarketHKEX, "2027-02-08", true, false},
		{"HKEX Christmas Eve half-day", MarketHKEX, "2027-12-24", false, true},
		{"HKEX Dec 27 closed", MarketHKEX, "2027-12-27", true, false},
		{"ChinaAShare Spring Festival", MarketChinaAShare, "2027-02-05", true, false},
		{"ChinaAShare National Day", MarketChinaAShare, "2027-10-07", true, false},
		{"TSE Vernal Equinox observed", MarketTSE, "2027-03-22", true, false},
		{"TSE Year-End closed", MarketTSE, "2027-12-31", true, false},
		{"TWSE settlement-only day", MarketTWSE, "2027-02-02", true, false},
		{"TWSE New Year 2028 observed", MarketTWSE, "2027-12-31", true, false},
		{"KRX Seollal substitute", MarketKRX, "2027-02-09", true, false},
		{"KRX Labor Day substitute", MarketKRX, "2027-05-03", true, false},
		{"KRX Constitution Day substitute", MarketKRX, "2027-07-19", true, false},
		{"KRX Year-End closing", MarketKRX, "2027-12-31", true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, err := time.Parse(time.DateOnly, tc.date)
			if err != nil {
				t.Fatal(err)
			}
			ds, err := Timeline(d, tc.market)
			if err != nil {
				t.Fatal(err)
			}
			if ds.IsHoliday != tc.wantHoliday || ds.IsHalfDay != tc.wantHalfDay {
				t.Errorf("%s %s: flags = (holiday=%v, halfDay=%v), want (%v, %v)",
					tc.market, tc.date, ds.IsHoliday, ds.IsHalfDay, tc.wantHoliday, tc.wantHalfDay)
			}
			if ds.HolidayName == "" {
				t.Errorf("%s %s: empty HolidayName", tc.market, tc.date)
			}
		})
	}
}
