package clock

import (
	"testing"
	"time"
)

// newYork stands in for the owner's local zone without depending on the
// machine's zone database.
func newYork(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("no zone database:", err)
	}
	return loc
}

func TestTodayLocalEveningIsNextUTCDay(t *testing.T) {
	local := newYork(t)
	// 21:30 EDT on 27 October is 01:30 UTC on 28 October.
	now := time.Date(2026, 10, 27, 21, 30, 0, 0, local)
	env := func(string) string { return "" }

	loc, err := Zone("", env, local)
	if err != nil {
		t.Fatal(err)
	}
	if got := Today(now, loc); got != "2026-10-27" {
		t.Fatalf("local today = %s", got)
	}
	loc, err = Zone("UTC", env, local)
	if err != nil {
		t.Fatal(err)
	}
	if got := Today(now, loc); got != "2026-10-28" {
		t.Fatalf("UTC today = %s", got)
	}
	loc, err = Zone("", func(k string) string {
		if k == EnvOffset {
			return "+00:00"
		}
		return ""
	}, local)
	if err != nil {
		t.Fatal(err)
	}
	if got := Today(now, loc); got != "2026-10-28" {
		t.Fatalf("TPT_TIME_OFFSET today = %s", got)
	}
}

func TestParseOffset(t *testing.T) {
	for in, want := range map[string]int{
		"UTC": 0, "+00:00": 0, "-04:00": -4 * 3600, "+0530": 5*3600 + 30*60, "-04": -4 * 3600,
	} {
		loc, err := ParseOffset(in)
		if err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if _, off := time.Date(2026, 1, 1, 0, 0, 0, 0, loc).Zone(); off != want {
			t.Fatalf("%s: offset %d, want %d", in, off, want)
		}
	}
	for _, bad := range []string{"", "EDT", "+5", "+25:00", "4:00"} {
		if _, err := ParseOffset(bad); err == nil {
			t.Fatalf("%q: no error", bad)
		}
	}
}

func TestParseTimestampAndOrder(t *testing.T) {
	local := newYork(t)
	a, err := ParseTimestamp("2026-10-27 12:33 EDT", local)
	if err != nil {
		t.Fatal(err)
	}
	if !a.Known || a.RFC3339() != "2026-10-27T12:33:00-04:00" {
		t.Fatalf("a = %+v", a)
	}
	b, _ := ParseTimestamp("2026-10-27 16:34 UTC", local)
	if !Before(a, b) {
		t.Fatal("12:33 EDT should be before 16:34 UTC")
	}
	c, _ := ParseTimestamp("2026-10-27 12:00 -0400", local)
	if !Before(c, a) {
		t.Fatal("12:00 -0400 should be before 12:33 EDT")
	}
	u, err := ParseTimestamp("2026-10-27 12:00 XYZT", local)
	if err != nil || u.Known {
		t.Fatalf("unknown zone: %+v, %v", u, err)
	}
	if _, err := ParseTimestamp("2026-10-27 12:00:01 EDT", local); err == nil {
		t.Fatal("seconds accepted")
	}
}

func TestDateArg(t *testing.T) {
	for in, want := range map[string]string{
		"today": "2026-10-28", "-3d": "2026-10-25", "-0d": "2026-10-28", "2026-01-02": "2026-01-02",
	} {
		got, err := DateArg(in, "2026-10-28")
		if err != nil || got != want {
			t.Fatalf("%s: %s, %v", in, got, err)
		}
	}
	if _, err := DateArg("yesterday", "2026-10-28"); err == nil {
		t.Fatal("yesterday accepted")
	}
}
