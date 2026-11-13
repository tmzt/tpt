package check

import (
	"strings"
	"time"

	"github.com/tmzt/tpt/internal/plan"
)

// checkLinks reports the parts of Rule 1.8 tpt can check, and cycles
// (plan 20261113_01, decision 7).
func checkLinks(r *Report, set *plan.Set, local *time.Location) {
	g := plan.Links(set, local)
	byFile := map[string]*plan.Plan{}
	for _, p := range set.Plans {
		byFile[p.File] = p
	}
	listed := map[[2]string]bool{} // consolidating plan, gathered plan
	for _, e := range g.Entries {
		if e.Key == "consolidates" {
			listed[[2]string{e.Plan.File, e.By.File}] = true
		}
	}
	for _, p := range set.Plans {
		if p.Err != nil || p.StatusBase != "Consolidated" || p.StatusBy == nil || p.StatusBy.External {
			continue
		}
		if byFile[p.StatusBy.File] != nil && !listed[[2]string{p.StatusBy.File, p.File}] {
			r.add("CONSOLIDATED_NOT_LISTED", Error, p.File, p.FM.Values["status"].Line,
				"Consolidated (by %s), but that plan's consolidates: does not list %s (Rule 1.8.1)", p.StatusBy.File, p.File)
		}
	}
	for _, e := range g.Entries {
		if !e.By.Exists {
			r.add("LIST_REF", Error, e.Plan.File, e.Line, "%s: entry %q names no file (looked for %s)", e.Key, e.Entry, e.By.File)
			continue
		}
		c := byFile[e.By.File]
		if c == nil || c.Err != nil {
			continue
		}
		switch e.Key {
		case "supersedes":
			if c.StatusBase != "Superseded" || c.StatusBy == nil || c.StatusBy.File != e.Plan.File {
				r.add("LIST_STATUS", Warning, e.Plan.File, e.Line,
					"supersedes: lists %s, whose status is %q, not Superseded (by this plan)", c.File, c.Status)
			}
		case "consolidates":
			if c.StatusBy != nil && c.StatusBy.File != e.Plan.File {
				r.add("LIST_STATUS", Warning, e.Plan.File, e.Line,
					"consolidates: lists %s, whose status %q names another plan", c.File, c.Status)
			}
		}
	}
	for _, c := range g.Cycles() {
		r.add("STATUS_CYCLE", Error, c[0], 0, "the links lead back to this plan: %s", strings.Join(append(c, c[0]), " -> "))
	}
}
