package guides

import (
	"embed"
	"fmt"
	"path"
	"strings"
)

//go:embed workspace-help/articles/*/*.md
var articles embed.FS

type Article struct {
	Title, Lead, Caption, GIF string
	Sections                  []Section
}

type Section struct {
	Title      string
	Paragraphs []string
}

// ReadArticle loads one self-contained Markdown page. The optional footer
// after the horizontal rule is for web readers. The app supplies local links.
func ReadArticle(topic string, number int) (Article, error) {
	name := fmt.Sprintf("workspace-help/articles/%s/%d.md", topic, number)
	src, err := articles.ReadFile(name)
	if err != nil {
		return Article{}, err
	}
	body, _, _ := strings.Cut(strings.ReplaceAll(string(src), "\r\n", "\n"), "\n---\n")
	blocks := strings.Split(strings.TrimSpace(body), "\n\n")
	if len(blocks) < 7 || !strings.HasPrefix(blocks[0], "# ") {
		return Article{}, fmt.Errorf("%s: expected title, lead, illustration and sections", name)
	}
	caption, link, ok := strings.Cut(blocks[2], "](")
	if !ok || !strings.HasPrefix(caption, "![") || !strings.HasSuffix(link, ".gif)") {
		return Article{}, fmt.Errorf("%s: expected a captioned GIF", name)
	}
	a := Article{
		Title:   strings.TrimSpace(blocks[0][2:]),
		Lead:    strings.Join(strings.Fields(blocks[1]), " "),
		Caption: strings.TrimSpace(caption[2:]),
		GIF:     path.Join(path.Dir(name), strings.TrimSuffix(link, ")")),
	}
	if a.Title == "" || a.Lead == "" || a.Caption == "" {
		return Article{}, fmt.Errorf("%s: empty article header", name)
	}
	for _, block := range blocks[3:] {
		if title, ok := strings.CutPrefix(block, "## "); ok {
			a.Sections = append(a.Sections, Section{Title: strings.TrimSpace(title)})
			continue
		}
		if len(a.Sections) == 0 || strings.HasPrefix(block, "#") || strings.TrimSpace(block) == "" {
			return Article{}, fmt.Errorf("%s: invalid paragraph", name)
		}
		section := &a.Sections[len(a.Sections)-1]
		section.Paragraphs = append(section.Paragraphs, strings.Join(strings.Fields(block), " "))
	}
	for i, s := range a.Sections {
		if s.Title == "" || len(s.Paragraphs) == 0 {
			return Article{}, fmt.Errorf("%s: incomplete section %d", name, i+1)
		}
	}
	return a, nil
}
