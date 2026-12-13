package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// searchEntry is one section of a docs page for the in-page search: the
// page's title, the section's heading (empty for the text before the first
// one), its URL and its words as plain text.
type searchEntry struct {
	Page    string `json:"p"`
	Heading string `json:"h,omitempty"`
	URL     string `json:"u"`
	Text    string `json:"t"`
}

var (
	reSearchMarks = regexp.MustCompile("[`*_|>]+")
	reSpaces      = regexp.MustCompile(`\s+`)
)

// searchIndex is docs/search.json: every page cut at its headings of level
// 2 and 3, as the "On this page" list shows them, each section linked by
// the id the page gives that heading.
func (set *docSet) searchIndex() []byte {
	var entries []searchEntry
	for _, sec := range set.Sections {
		for _, p := range sec.Pages {
			entries = append(entries, pageEntries(p)...)
		}
	}
	out, err := json.Marshal(entries)
	if err != nil {
		panic(err) // plain strings only
	}
	return out
}

// pageEntries cuts one page into sections. Heading ids follow the renderer
// (markdown.go): slug of the plain text, "-2", "-3" for repeats, counted
// over every heading level, and nothing inside a code block is a heading.
func pageEntries(p *docPage) []searchEntry {
	base := "/docs/" + p.Slug + "/"
	cur := searchEntry{Page: p.Title, URL: base}
	var text strings.Builder
	var entries []searchEntry
	flush := func() {
		cur.Text = strings.TrimSpace(reSpaces.ReplaceAllString(text.String(), " "))
		if cur.Text != "" || cur.Heading != "" {
			entries = append(entries, cur)
		}
		text.Reset()
	}

	ids := map[string]int{}
	fenced := false
	for _, line := range strings.Split(p.Source, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			fenced = !fenced
			continue
		}
		if !fenced && strings.HasPrefix(line, "#") {
			level := len(line) - len(strings.TrimLeft(line, "#"))
			if level == 1 {
				continue
			}
			title := plain(strings.TrimSpace(line[level:]))
			id := slug(title)
			if n := ids[id]; n > 0 {
				id = fmt.Sprintf("%s-%d", id, n+1)
			}
			ids[id]++
			if level <= 3 {
				flush()
				cur = searchEntry{Page: p.Title, Heading: title, URL: base + "#" + id}
				continue
			}
			text.WriteString(title + " ")
			continue
		}
		if !fenced {
			line = reLink.ReplaceAllString(line, "$1")
			line = reSearchMarks.ReplaceAllString(line, " ")
		}
		text.WriteString(line + " ")
	}
	flush()
	return entries
}
