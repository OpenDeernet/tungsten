package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// Every search result links to a heading the page really has, and every
// heading of the "On this page" list has its section in the index.
func TestSearchIndexMatchesThePages(t *testing.T) {
	s, err := load()
	if err != nil {
		t.Fatal(err)
	}
	var entries []searchEntry
	if err := json.Unmarshal(s.docs.searchIndex(), &entries); err != nil {
		t.Fatal(err)
	}
	sections := map[string]bool{}
	for _, e := range entries {
		sections[e.URL] = true
		slug, id, _ := strings.Cut(strings.TrimPrefix(e.URL, "/docs/"), "/#")
		slug = strings.TrimSuffix(slug, "/")
		if id == "" {
			continue
		}
		html, err := s.renderDoc(s.docs, slug)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(html), `id="`+id+`"`) {
			t.Errorf("%s: the page has no heading %q", e.URL, id)
		}
	}
	for _, p := range s.docs.Pages {
		for _, h := range p.Headings {
			if u := "/docs/" + p.Slug + "/#" + h.ID; !sections[u] {
				t.Errorf("no section for %s", u)
			}
		}
	}
	if len(entries) < 100 {
		t.Errorf("only %d sections", len(entries))
	}
}
