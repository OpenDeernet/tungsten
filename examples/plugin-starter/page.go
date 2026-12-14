package announcements

import (
	"strings"

	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin/page"
)

// page lists the published announcements for everyone the panel lets in.
//
// With roles on, a page without Can is the super role's. This one is for
// every panel user, so it says so with a Can of its own. A page meant for
// the super role only that also takes an option would check admin.Super
// first in its Can, since giving it a Can turns that default off.
func (p *Plugin) page() page.Page {
	return page.New("team-news", "Team news").Group("Team").Icon("newspaper").
		Description("What the team has announced, newest first.").
		Can(func(*web.Request) error { return nil }).
		Blocks(page.MarkdownFunc(news))
}

// news writes the last 20 published announcements as Markdown. The panel's
// interface escapes every character before it formats Markdown and keeps
// only safe links, so text people typed is safe to show.
func news(r *web.Request) (string, error) {
	list, err := published(r, 20)
	if err != nil {
		return "", err
	}
	if len(list) == 0 {
		return "Nothing announced yet.", nil
	}
	var b strings.Builder
	for _, a := range list {
		b.WriteString("### " + a.Title + "\n\n" + a.CreatedAt.Format("2 January 2006") + "\n\n" + a.Body + "\n\n")
	}
	return b.String(), nil
}
