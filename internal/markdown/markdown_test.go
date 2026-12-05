package markdown

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestParseFrontmatter(t *testing.T) {
	source := []byte("---\nTitel: Kebabrullar \nBeskrivning: \nTaggar:\n    - kött\n    - bröd\nOlistad: true\nLänk: https://example.com/a:b\n---\n\n# Heading\n")

	meta, body := parseFrontmatter(source)

	want := map[string]any{
		"Titel":       "Kebabrullar",
		"Beskrivning": nil,
		"Taggar":      []any{"kött", "bröd"},
		"Olistad":     true,
		"Länk":        "https://example.com/a:b",
	}
	if !reflect.DeepEqual(meta, want) {
		t.Fatalf("meta = %#v, want %#v", meta, want)
	}

	if got, want := string(body), "\n# Heading\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestParseFrontmatterVariants(t *testing.T) {
	t.Run("Absent", func(t *testing.T) {
		source := []byte("**text**\n")
		meta, body := parseFrontmatter(source)

		if meta != nil {
			t.Fatalf("meta = %#v, want nil", meta)
		}
		if !reflect.DeepEqual(body, source) {
			t.Fatalf("body = %q, want %q", body, source)
		}
	})

	t.Run("Unterminated", func(t *testing.T) {
		source := []byte("---\nTitel: Test\n")
		meta, body := parseFrontmatter(source)

		if meta != nil {
			t.Fatalf("meta = %#v, want nil", meta)
		}
		if !reflect.DeepEqual(body, source) {
			t.Fatalf("body = %q, want %q", body, source)
		}
	})

	t.Run("CRLF and comment", func(t *testing.T) {
		source := []byte("---\r\n# comment\r\nTitel: Test\r\nTaggar:\r\n\t- ett\r\n---\r\nText\r\n")
		meta, body := parseFrontmatter(source)

		want := map[string]any{"Titel": "Test", "Taggar": []any{"ett"}}
		if !reflect.DeepEqual(meta, want) {
			t.Fatalf("meta = %#v, want %#v", meta, want)
		}
		if got, want := string(body), "Text\n"; got != want {
			t.Fatalf("body = %q, want %q", got, want)
		}
	})
}

func TestExpandEmoji(t *testing.T) {
	got := string(expandEmoji([]byte(":salt: :unknown: 🌾")))
	if want := "🧂 :unknown: 🌾"; got != want {
		t.Fatalf("expandEmoji() = %q, want %q", got, want)
	}
}

// A new shortcode in a recipe must be added to the map, or it would render
// literally instead of as an emoji.
func TestContentShortcodesAreKnown(t *testing.T) {
	shortcode := regexp.MustCompile(`:[a-z0-9_+-]+:`)

	entries, err := os.ReadDir(filepath.Join("..", "..", "content"))
	if err != nil {
		t.Fatal(err)
	}

	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}

		source, err := os.ReadFile(filepath.Join("..", "..", "content", entry.Name()))
		if err != nil {
			t.Fatal(err)
		}

		for _, match := range shortcode.FindAllString(string(source), -1) {
			name := strings.Trim(match, ":")
			if _, ok := emojiShortcodes[name]; !ok {
				t.Errorf("%s: unknown shortcode %s", entry.Name(), match)
			}
		}
	}
}

func TestParse(t *testing.T) {
	doc, err := Parse([]byte("---\nTitel: Test\n---\n\n**modig** :salt:\n"))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if got, want := doc.Meta["Titel"], "Test"; got != want {
		t.Fatalf("Titel = %v, want %v", got, want)
	}
	if !strings.Contains(doc.HTML, "<strong>modig</strong> 🧂") {
		t.Fatalf("HTML = %q", doc.HTML)
	}
}
