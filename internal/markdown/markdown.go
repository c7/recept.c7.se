// Package markdown renders the small subset of Markdown used by the recipes.
//
// Frontmatter is parsed locally and emoji shortcodes are expanded before the
// body is handed to goldmark, which remains the only external dependency.
package markdown

import (
	"bytes"

	goldmark "github.com/yuin/goldmark"
	"github.com/yuin/goldmark/parser"
)

var renderer = goldmark.New(goldmark.WithParserOptions(parser.WithAutoHeadingID()))

// Document is a parsed recipe: its frontmatter and rendered body HTML.
type Document struct {
	Meta map[string]any
	HTML string
}

// Parse parses frontmatter and renders the remaining Markdown to HTML.
func Parse(source []byte) (Document, error) {
	meta, body := parseFrontmatter(source)
	body = expandEmoji(body)

	var buf bytes.Buffer
	if err := renderer.Convert(body, &buf); err != nil {
		return Document{}, err
	}

	return Document{Meta: meta, HTML: buf.String()}, nil
}
