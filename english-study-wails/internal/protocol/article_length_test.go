package protocol

import (
	"strings"
	"testing"

	"english-study/internal/store"
)

func TestSuggestArticleLength(t *testing.T) {
	tests := []struct {
		name        string
		count       int
		articleType string
		want        int
	}{
		{name: "five story words", count: 5, articleType: "funny short story", want: 130},
		{name: "ten story words", count: 10, articleType: "short story", want: 180},
		{name: "fifteen story words", count: 15, articleType: "short story", want: 230},
		{name: "dialogue is shorter", count: 15, articleType: "daily conversation", want: 200},
		{name: "Chinese dialogue is shorter", count: 15, articleType: "日常对话", want: 200},
		{name: "report is longer", count: 15, articleType: "work report", want: 260},
		{name: "Chinese report is longer", count: 15, articleType: "工作报告", want: 260},
		{name: "minimum", count: 0, articleType: "story", want: 100},
		{name: "maximum", count: 500, articleType: "report", want: 1200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SuggestArticleLength(tt.count, tt.articleType); got != tt.want {
				t.Fatalf("SuggestArticleLength(%d, %q) = %d, want %d", tt.count, tt.articleType, got, tt.want)
			}
		})
	}
}

func TestBuildArticlePromptRequestsMarkdownJSON(t *testing.T) {
	prompt := BuildArticlePrompt(store.GenerationRequest{
		RequestCode:   "AR-TEST",
		SelectedWords: []string{"make", "time"},
		ArticleType:   "short story",
		Topic:         "daily life",
		CEFRLevel:     "B1",
		TargetLength:  180,
		Style:         "natural",
	})
	if !strings.Contains(prompt, "Markdown document") || !strings.Contains(prompt, "fenced JSON code block") {
		t.Fatalf("article prompt does not request Markdown-wrapped JSON:\n%s", prompt)
	}
	if strings.Contains(prompt, "Do not use Markdown or code fences") {
		t.Fatal("article prompt still forbids Markdown")
	}
}
