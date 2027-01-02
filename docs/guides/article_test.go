package guides

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
	"testing"
)

func TestWorkspaceArticles(t *testing.T) {
	index, err := os.ReadFile("workspace-help/README.md")
	if err != nil {
		t.Fatal(err)
	}
	topics, err := articles.ReadDir("workspace-help/articles")
	if err != nil {
		t.Fatal(err)
	}
	for _, topic := range topics {
		t.Run(topic.Name(), func(t *testing.T) {
			var pages [3]Article
			for i := range pages {
				a, err := ReadArticle(topic.Name(), i+1)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := fs.Stat(WorkspaceGIFs, a.GIF); err != nil {
					t.Error(err)
				}
				link := fmt.Sprintf("[%s](articles/%s/%d.md)", a.Title, topic.Name(), i+1)
				if !strings.Contains(string(index), link) {
					t.Errorf("missing index entry %s", link)
				}
				pages[i] = a
			}
			for i := range pages {
				file := path.Join("workspace-help/articles", topic.Name(), fmt.Sprintf("%d.md", i+1))
				src, err := articles.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				for j, related := range pages {
					link := fmt.Sprintf("[%s](%d.md)", related.Title, j+1)
					if i != j && !strings.Contains(string(src), link) {
						t.Errorf("%s: missing related article %s", file, link)
					}
				}
			}
		})
	}
}
