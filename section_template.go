package editorial

import (
	"webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/layout/landing"
	"webtyp.com/markdowntext"
	"webtyp.com/publicsite"
)

const (
	labelNews       lang.Text = "News"
	labelReadMore   lang.Text = "Read more"
	articlesPathDir           = "noticias/"
)

// ArticlesTemplate is the publicsite.SectionTemplate for published editorial articles (D7, D8).
// It draws a card grid on the landing page and emits one static subpage per article under /noticias/<slug>/.
type ArticlesTemplate struct{}

func (ArticlesTemplate) SectionKind() string     { return publicsite.SectionArticles }
func (ArticlesTemplate) SectionLabel() lang.Text { return labelNews }

func (ArticlesTemplate) HasContent(_ publicsite.Section, snap publicsite.Snapshot) bool {
	return len(snap.Articles) > 0
}

func (ArticlesTemplate) DrawSection(sec publicsite.Section, snap publicsite.Snapshot) *landing.Section {
	readMore := lang.Translate(labelReadMore).String()
	cards := make([]landing.Card, 0, len(snap.Articles))
	for _, a := range snap.Articles {
		href := ""
		if a.Slug != "" {
			href = "/" + articlesPathDir + a.Slug + "/"
		}
		cards = append(cards, landing.Card{
			Title:       a.Title,
			Description: a.Summary,
			Image:       a.Image,
			Href:        href,
			LinkLabel:   readMore,
		})
	}
	return landing.CardsLed(sec.Title, sec.Subtitle, cards...)
}

func (ArticlesTemplate) Pages(snap publicsite.Snapshot) []publicsite.PublicPage {
	var pages []publicsite.PublicPage
	for _, a := range snap.Articles {
		if a.Slug == "" {
			continue
		}
		article := html.Article().Child(html.H1().Text(a.Title))
		if a.Summary != "" {
			article.Child(html.P().Text(a.Summary))
		}
		for _, el := range markdowntext.Elements(a.Body) {
			article.Child(el)
		}
		pages = append(pages, publicsite.PublicPage{
			Path:        articlesPathDir + a.Slug + "/index.html",
			Title:       a.Title,
			Description: a.Summary,
			Body:        html.Main().Child(article),
		})
	}
	return pages
}

// SectionTemplates returns the open public website templates contributed by editorial.
func (m *Module) SectionTemplates() []publicsite.SectionTemplate {
	return []publicsite.SectionTemplate{ArticlesTemplate{}}
}
