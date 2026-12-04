package frontmatter

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func parse(t *testing.T, src string) *Doc {
	t.Helper()
	d, err := Parse(strings.Split(strings.TrimPrefix(src, "\n"), "\n"), 2)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestSubset(t *testing.T) {
	d := parse(t, `
title: tpt queries, listing: and more
date: 2026-10-27
status: Superseded (by 20261027_02_TPT_QUERY_PLAN)
# a comment
covers:
  - "a quoted item with \"quotes\" and a \\ backslash,
    continued on a further line"
  - a plain item
    continued
sources: []
related: docs/design/X.md (one scalar)
living_sections:
    - L3
summary: a plain scalar
  continued at the key level`)
	want := []string{"title", "date", "status", "covers", "sources", "related", "living_sections", "summary"}
	if !reflect.DeepEqual(d.Keys, want) {
		t.Fatalf("keys %v", d.Keys)
	}
	if got := d.Values["title"].Scalar; got != "tpt queries, listing: and more" {
		t.Fatalf("title %q", got)
	}
	covers := d.Values["covers"].List
	if len(covers) != 2 ||
		covers[0] != `a quoted item with "quotes" and a \ backslash, continued on a further line` ||
		covers[1] != "a plain item continued" {
		t.Fatalf("covers %q", covers)
	}
	if v := d.Values["sources"]; !v.IsList || len(v.List) != 0 {
		t.Fatalf("sources %+v", v)
	}
	if got := d.Values["related"].Strings(); len(got) != 1 {
		t.Fatalf("related %q", got)
	}
	if got := d.Values["living_sections"].List; !reflect.DeepEqual(got, []string{"L3"}) {
		t.Fatalf("living %q", got)
	}
	if got := d.Values["summary"].Scalar; got != "a plain scalar continued at the key level" {
		t.Fatalf("summary %q", got)
	}
	if d.Values["covers"].Line != 6 {
		t.Fatalf("covers line %d", d.Values["covers"].Line)
	}
}

func TestErrorsCarryTheirLine(t *testing.T) {
	cases := map[string]int{
		"title: x\nTitle: y":                   3,
		"covers:\n  - a\n stray":               4,
		"covers:\n  - a: b\n  - |+\n    block": 4,
		"covers:\n  - \"never closed\ndate: x": 3,
		"title: \"bad \\n escape\"":            2,
		"title: x\ntitle: y":                   3,
		"related:\n  - {a: 1}":                 3,
		"title: \"closed\" trailing":           2,
		"key with space: x":                    2,
		"covers: >2\n  a":                      2,
		"covers: |+\n  a":                      2,
		"covers: > folded":                     2,
		"covers:\n  - >+\n    a":               3,
		"covers:\n  - >\n      a\n     b":      5,
		"covers: >\n    a\n  b":                4,
	}
	for src, line := range cases {
		_, err := Parse(strings.Split(src, "\n"), 2)
		var fe *Error
		if !errors.As(err, &fe) {
			t.Fatalf("%q: err = %v", src, err)
		}
		if fe.Line != line {
			t.Fatalf("%q: line %d, want %d (%v)", src, fe.Line, line, fe)
		}
	}
}

func TestBlockScalars(t *testing.T) {
	d := parse(t, `
covers: >
  A modal layer for libcontrols: a persistent
  ModalState, and its integration
  into ControlHost.
folded_strip: >-
  one
  two

  new paragraph
    kept indent
  back
literal: |
  line one
    indented

  line three
literal_strip: |-
  only
empty: >
title: after`)
	for key, want := range map[string]string{
		"covers":        "A modal layer for libcontrols: a persistent ModalState, and its integration into ControlHost.",
		"folded_strip":  "one two\nnew paragraph\n  kept indent\nback",
		"literal":       "line one\n  indented\n\nline three",
		"literal_strip": "only",
		"empty":         "",
		"title":         "after",
	} {
		if v := d.Values[key]; v.IsList || v.Scalar != want {
			t.Errorf("%s: %q, want %q", key, v.Scalar, want)
		}
	}
	if d.Values["title"].Line != 21 {
		t.Errorf("title line %d", d.Values["title"].Line)
	}
}

func TestBlockScalarsInListItems(t *testing.T) {
	d := parse(t, `
sources:
  - >
    The owner (2026-10-28, verbatim): "plan those
    in appropriate repos"
  - a plain item
  - |-
    line one
    line two
  - >
title: after`)
	want := []string{`The owner (2026-10-28, verbatim): "plan those in appropriate repos"`, "a plain item", "line one\nline two", ""}
	if got := d.Values["sources"].List; !reflect.DeepEqual(got, want) {
		t.Fatalf("sources %q", got)
	}
	if d.Values["title"].Scalar != "after" {
		t.Fatalf("title %q", d.Values["title"].Scalar)
	}
}
