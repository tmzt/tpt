// Package clock gives tpt its notion of today and orders the timestamps
// written in planning documents.
//
// The instant always comes from the system clock; --time-offset (or
// TPT_TIME_OFFSET) changes only the zone in which today is computed.
package clock

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// EnvOffset is the environment variable read when --time-offset is not
// given.
const EnvOffset = "TPT_TIME_OFFSET"

var offsetRE = regexp.MustCompile(`^([+-])(\d{2})(?::?(\d{2}))?$`)

// ParseOffset parses UTC, Z, or an offset such as +00:00, -04:00, +0530 or
// -04 into a fixed zone.
func ParseOffset(s string) (*time.Location, error) {
	s = strings.TrimSpace(s)
	if strings.EqualFold(s, "UTC") || s == "Z" {
		return time.UTC, nil
	}
	m := offsetRE.FindStringSubmatch(s)
	if m == nil {
		return nil, fmt.Errorf("time offset %q: want UTC or ±HH:MM", s)
	}
	h, _ := strconv.Atoi(m[2])
	min := 0
	if m[3] != "" {
		min, _ = strconv.Atoi(m[3])
	}
	if h > 14 || min > 59 {
		return nil, fmt.Errorf("time offset %q out of range", s)
	}
	secs := h*3600 + min*60
	if m[1] == "-" {
		secs = -secs
	}
	return time.FixedZone(s, secs), nil
}

// Zone chooses the zone for today: the flag when given, else the
// environment variable when set, else local.
func Zone(flag string, getenv func(string) string, local *time.Location) (*time.Location, error) {
	if flag == "" {
		flag = getenv(EnvOffset)
	}
	if flag == "" {
		return local, nil
	}
	return ParseOffset(flag)
}

// Today is the date of now in loc, as YYYY-MM-DD.
func Today(now time.Time, loc *time.Location) string {
	return now.In(loc).Format("2006-01-02")
}

// knownZones are the abbreviations recognised beyond the local zone's own.
var knownZones = map[string]int{
	"UTC": 0, "GMT": 0,
	"EST": -5 * 3600, "EDT": -4 * 3600,
	"CST": -6 * 3600, "CDT": -5 * 3600,
	"MST": -7 * 3600, "MDT": -6 * 3600,
	"PST": -8 * 3600, "PDT": -7 * 3600,
}

// ZoneOffset maps a zone as written in a timestamp to seconds east of UTC:
// an explicit offset, the local zone's own abbreviations in that year, then
// a fixed table. ok is false for a zone it does not know.
func ZoneOffset(zone string, year int, local *time.Location) (secs int, ok bool) {
	if m := offsetRE.FindStringSubmatch(zone); m != nil {
		loc, err := ParseOffset(zone)
		if err != nil {
			return 0, false
		}
		_, off := time.Date(year, 1, 1, 0, 0, 0, 0, loc).Zone()
		return off, true
	}
	if local != nil {
		for _, month := range []time.Month{time.January, time.July} {
			name, off := time.Date(year, month, 1, 12, 0, 0, 0, local).Zone()
			if name == zone {
				return off, true
			}
		}
	}
	off, ok := knownZones[zone]
	return off, ok
}

// Timestamp is a time as written in a planning document,
// "YYYY-MM-DD HH:MM ZONE".
type Timestamp struct {
	Text  string
	Day   string // YYYY-MM-DD as written
	Time  time.Time
	Known bool // the zone mapped to an offset; Time is meaningful
}

// ParseTimestamp reads "2026-10-27 12:33 EDT". An unknown zone gives a
// Timestamp with Known false; a malformed text is an error.
func ParseTimestamp(text string, local *time.Location) (Timestamp, error) {
	i := strings.LastIndexByte(text, ' ')
	if i < 0 {
		return Timestamp{}, fmt.Errorf("timestamp %q has no zone", text)
	}
	wall, zone := text[:i], text[i+1:]
	t, err := time.ParseInLocation("2006-01-02 15:04", wall, time.UTC)
	if err != nil {
		return Timestamp{}, fmt.Errorf("timestamp %q: %v", text, err)
	}
	ts := Timestamp{Text: text, Day: wall[:10]}
	if off, ok := ZoneOffset(zone, t.Year(), local); ok {
		ts.Time = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), 0, 0, time.FixedZone(zone, off))
		ts.Known = true
	}
	return ts, nil
}

// Before reports whether a is earlier than b: by instant when both zones are
// known, else by their text.
func Before(a, b Timestamp) bool {
	if a.Known && b.Known {
		return a.Time.Before(b.Time)
	}
	return a.Text < b.Text
}

// RFC3339 is the timestamp's instant in RFC 3339, or "" for an unknown zone.
func (t Timestamp) RFC3339() string {
	if !t.Known {
		return ""
	}
	return t.Time.Format(time.RFC3339)
}

// DateArg reads a --since or --until value: YYYY-MM-DD, today, or -<n>d.
func DateArg(s, today string) (string, error) {
	if s == "today" {
		return today, nil
	}
	if strings.HasPrefix(s, "-") && strings.HasSuffix(s, "d") {
		n, err := strconv.Atoi(s[1 : len(s)-1])
		if err == nil && n >= 0 {
			t, _ := time.Parse("2006-01-02", today)
			return t.AddDate(0, 0, -n).Format("2006-01-02"), nil
		}
	}
	if _, err := time.Parse("2006-01-02", s); err == nil {
		return s, nil
	}
	return "", fmt.Errorf("date %q: want YYYY-MM-DD, today or -<n>d", s)
}
