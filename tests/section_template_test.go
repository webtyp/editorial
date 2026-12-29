package tests

import (
	"strings"
	"testing"

	"webtyp.com/editorial"
	"webtyp.com/publicsite"
)

func TestArticlesTemplate_DrawsCardsAndSubpages(t *testing.T) {
	tmpl := editorial.ArticlesTemplate{}
	if tmpl.SectionKind() != publicsite.SectionArticles {
		t.Fatalf("SectionKind = %q, want %q", tmpl.SectionKind(), publicsite.SectionArticles)
	}
	empty := publicsite.Snapshot{}
	if tmpl.HasContent(publicsite.Section{}, empty) {
		t.Fatal("HasContent must be false without articles")
	}

	snap := publicsite.Snapshot{
		Brand: publicsite.BrandInfo{Name: "Clínica Demo"},
		Articles: []publicsite.ArticleItem{{
			Slug:    "nuevo-horario",
			Title:   "Nuevo horario de verano",
			Summary: "Atendemos desde las 08:00.",
			Body:    "Desde enero atendemos **todos los sábados**.",
		}},
		Sections: []publicsite.Section{{
			Id:        "sec-news",
			Kind:      publicsite.SectionArticles,
			Title:     "Noticias",
			IsVisible: true,
		}},
		Templates: []publicsite.SectionTemplate{tmpl},
	}
	if !tmpl.HasContent(snap.Sections[0], snap) {
		t.Fatal("HasContent must be true when articles exist")
	}
	files := publicsite.BuildArtifacts(snap, "")
	foundLanding, foundSub := false, false
	for _, f := range files {
		if f.Path == "index.html" && strings.Contains(string(f.Content), "/noticias/nuevo-horario/") {
			foundLanding = true
		}
		if f.Path == "noticias/nuevo-horario/index.html" && strings.Contains(string(f.Content), "<strong>todos los sábados</strong>") {
			foundSub = true
		}
	}
	if !foundLanding || !foundSub {
		t.Fatalf("foundLanding=%v foundSub=%v", foundLanding, foundSub)
	}
}
