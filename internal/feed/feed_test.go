package feed

import (
	"strings"
	"testing"

	"go.stevedylan.dev/content"
	"go.stevedylan.dev/internal/config"
)

func TestAbsolutizeImages(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "root-relative src gets site prefix",
			in:   `<p><img src="/blog-images/x.png" alt="cover"></p>`,
			want: `<p><img src="` + config.Site.SiteURL + `/blog-images/x.png" alt="cover"></p>`,
		},
		{
			name: "absolute https src untouched",
			in:   `<img src="https://files.example.com/a.png">`,
			want: `<img src="https://files.example.com/a.png">`,
		},
		{
			name: "protocol-relative src untouched",
			in:   `<img src="//cdn.example.com/a.png">`,
			want: `<img src="//cdn.example.com/a.png">`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := absolutizeImages(tt.in); got != tt.want {
				t.Errorf("absolutizeImages() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPostContentAbsolutizesImages(t *testing.T) {
	p := content.Post{
		Raw: []byte("Hello\n\n![cover](/blog-images/cover.png)\n"),
	}
	html := postContent(p)
	want := `src="` + config.Site.SiteURL + `/blog-images/cover.png"`
	if !strings.Contains(html, want) {
		t.Errorf("postContent() = %q, want img src %q", html, want)
	}
	if strings.Contains(html, `src="/blog-images/cover.png"`) {
		t.Errorf("postContent() = %q, still contains root-relative src", html)
	}
}
