package plan

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

// FindError is a <name> that matches no plan, or more than one.
type FindError struct {
	Ambiguous  bool
	Name       string
	Candidates []string // files, relative to the root
}

func (e *FindError) Error() string {
	if e.Ambiguous {
		return fmt.Sprintf("%q matches more than one plan", e.Name)
	}
	return fmt.Sprintf("no plan matches %q", e.Name)
}

var (
	dateNNRE = regexp.MustCompile(`^(\d{8})_(\d{2})$`)
	nnRE     = regexp.MustCompile(`^\d{2}$`)
)

// Find resolves a <name> (plan 20261027_02, decision 7), tried in order: a
// file name or path; a base name; YYYYMMDD_NN; NN alone, today's plan with
// that number; a case-insensitive substring of the name part matching one
// file. abs resolves a relative path argument; today is YYYY-MM-DD.
func (s *Set) Find(name, today string, abs func(string) string) (*Plan, error) {
	files := func(ps []*Plan) []string {
		out := []string{}
		for _, p := range ps {
			out = append(out, p.File)
		}
		return out
	}
	pick := func(ps []*Plan) (*Plan, error) {
		switch len(ps) {
		case 0:
			return nil, nil
		case 1:
			return ps[0], nil
		}
		return nil, &FindError{Ambiguous: true, Name: name, Candidates: files(ps)}
	}
	where := func(f func(*Plan) bool) []*Plan {
		var out []*Plan
		for _, p := range s.Plans {
			if f(p) {
				out = append(out, p)
			}
		}
		return out
	}

	// 1. A file name or a path to one.
	if strings.HasSuffix(name, ".md") || strings.Contains(name, "/") {
		if !strings.Contains(name, "/") {
			if p, err := pick(where(func(p *Plan) bool { return p.Base+".md" == name })); p != nil || err != nil {
				return p, err
			}
		}
		target := abs(name)
		if p, err := pick(where(func(p *Plan) bool {
			return filepath.Join(s.Root, filepath.FromSlash(p.File)) == target
		})); p != nil || err != nil {
			return p, err
		}
		return nil, &FindError{Name: name, Candidates: []string{}}
	}
	// 2. A base name.
	if p, err := pick(where(func(p *Plan) bool { return p.Base == name })); p != nil || err != nil {
		return p, err
	}
	// 3. YYYYMMDD_NN.
	if dateNNRE.MatchString(name) {
		if p, err := pick(where(func(p *Plan) bool { return strings.HasPrefix(p.Base, name+"_") })); p != nil || err != nil {
			return p, err
		}
		return nil, &FindError{Name: name, Candidates: []string{}}
	}
	// 4. NN alone: today's plan with that number.
	if nnRE.MatchString(name) {
		day := strings.ReplaceAll(today, "-", "")
		if p, err := pick(where(func(p *Plan) bool { return strings.HasPrefix(p.Base, day+"_"+name+"_") })); p != nil || err != nil {
			return p, err
		}
		same := where(func(p *Plan) bool { return fmt.Sprintf("%02d", p.NN) == name })
		cands := []string{}
		for i := len(same) - 1; i >= 0 && len(cands) < 5; i-- {
			cands = append(cands, same[i].File)
		}
		return nil, &FindError{Name: name, Candidates: cands}
	}
	// 5. A substring of the name part.
	low := strings.ToLower(name)
	if p, err := pick(where(func(p *Plan) bool { return strings.Contains(strings.ToLower(p.Name), low) })); p != nil || err != nil {
		return p, err
	}
	return nil, &FindError{Name: name, Candidates: []string{}}
}
