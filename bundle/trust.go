package bundle

import (
	"regexp"
	"strings"
	"time"
)

// The trust tiers of OKF v0.3 section 5.3, lowest to highest.
const (
	TierUnverified       = "unverified"
	TierMachineConfirmed = "machine-confirmed"
	TierHumanReviewed    = "human-reviewed"
)

var (
	dateRE     = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	dateTimeRE = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[Tt]\d{2}:\d{2}:\d{2}(\.\d+)?([Zz]|[+-]\d{2}:\d{2})$`)
)

// ParseTime parses a timestamp in one of the two forms of OKF v0.3 section 5: an RFC 3339 date-time
// with an offset, or a date alone, which means the start of that day in UTC.
func ParseTime(s string) (time.Time, bool) {
	if dateRE.MatchString(s) {
		t, err := time.Parse(time.DateOnly, s)
		return t, err == nil
	}
	if !dateTimeRE.MatchString(s) {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, strings.ToUpper(s))
	return t, err == nil
}

// Status returns the concept's lifecycle status, per OKF v0.3 section 5.4. An absent status reads as
// stable. A value outside draft, stable, and deprecated is returned as written, and is not current.
func (d *Document) Status() string {
	if s := d.String("status"); s != "" {
		return s
	}
	return "stable"
}

// TrustTier derives the concept's trust tier from its current verification events, per OKF v0.3
// section 5.3. An event is current when its at is at or after generated.at, or when generated.at is
// absent. An event without by, or with an at that fails to parse, is ignored (section 5.2).
func (d *Document) TrustTier() string {
	g, _ := d.Frontmatter["generated"].(map[string]any)
	since, cutoff := ParseTime(scalar(g["at"]))
	tier := TierUnverified
	for _, e := range d.Maps("verified") {
		by := scalar(e["by"])
		at, ok := ParseTime(scalar(e["at"]))
		if by == "" || !ok || (cutoff && at.Before(since)) {
			continue
		}
		if strings.HasPrefix(by, "human:") {
			return TierHumanReviewed
		}
		tier = TierMachineConfirmed
	}
	return tier
}

// StaleAfter returns the instant stale_after names. set reports whether the key holds a value, and
// ok whether that value parses. A set value that fails to parse never reads as fresh (section 5.5).
func (d *Document) StaleAfter() (at time.Time, set, ok bool) {
	s := d.String("stale_after")
	if s == "" {
		return time.Time{}, false, false
	}
	at, ok = ParseTime(s)
	return at, true, ok
}
