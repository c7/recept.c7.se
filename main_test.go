package main

import (
	"encoding/json"
	"html"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

func fixtureContent() fstest.MapFS {
	return fstest.MapFS{
		"Det-fantastiska-brödet.md": &fstest.MapFile{Data: []byte(`---
Titel: Det fantastiska brödet
Beskrivning: Ett gott bröd
Taggar:
    - bröd
---

## Ingredienser

- **5 dl** vatten
`)},
		"Hemligt-recept.md": &fstest.MapFile{Data: []byte(`---
Olistad: true
Titel: Hemligt recept
Taggar:
    - hemligt
---

## Gör så här

1. Gör det.
`)},
		"bild.jpg": &fstest.MapFile{Data: []byte("image")},
	}
}

func fixtureApp(t *testing.T) *App {
	t.Helper()

	contentFS := fixtureContent()

	recipes, err := parseRecipes(contentFS)
	if err != nil {
		t.Fatalf("parseRecipes() error = %v", err)
	}

	staticFS, err := fs.Sub(staticAssets, "static")
	if err != nil {
		t.Fatalf("fs.Sub() error = %v", err)
	}

	return NewApp(recipes, contentFS, staticFS)
}

func get(t *testing.T, app *App, path string) *httptest.ResponseRecorder {
	t.Helper()

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, path, nil)
	app.ServeHTTP(w, r)

	return w
}

func TestGetPort(t *testing.T) {
	t.Run("OK", func(t *testing.T) {
		getenv := func(string) string { return "1234" }

		if got, want := getPort(getenv), "1234"; got != want {
			t.Fatalf("getPort(getenv) = %q, want %q", got, want)
		}
	})

	t.Run("Default", func(t *testing.T) {
		getenv := func(string) string { return "" }

		if got, want := getPort(getenv), defaultPort; got != want {
			t.Fatalf("getPort(getenv) = %q, want %q", got, want)
		}
	})
}

func TestParseRecipes(t *testing.T) {
	recipes, err := parseRecipes(fixtureContent())
	if err != nil {
		t.Fatalf("parseRecipes() error = %v", err)
	}

	if got, want := len(recipes), 2; got != want {
		t.Fatalf("len(recipes) = %d, want %d", got, want)
	}

	var bread Recipe
	for _, recipe := range recipes {
		if recipe.Path == "Det-fantastiska-brödet.md" {
			bread = recipe
		}
	}

	if got, want := titleOf(bread.Meta), "Det fantastiska brödet"; got != want {
		t.Fatalf("Titel = %q, want %q", got, want)
	}

	if !strings.Contains(string(bread.Data), "Ingredienser") {
		t.Fatalf("rendered markdown = %q, want it to contain %q", bread.Data, "Ingredienser")
	}
}

func TestIndex(t *testing.T) {
	w := get(t, fixtureApp(t), "/")

	if got, want := w.Code, http.StatusOK; got != want {
		t.Fatalf("w.Code = %d, want %d", got, want)
	}

	body := w.Body.String()
	for _, want := range []string{
		`<html lang="sv">`,
		`name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover"`,
		`<h1 class="site-title">Recept</h1>`,
		`<h2 class="recipe-title">`,
		`>Det fantastiska brödet</a>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("index body does not contain %q", want)
		}
	}

	for _, unwanted := range []string{"Hemligt recept", `id="filters"`, `<button`} {
		if strings.Contains(body, unwanted) {
			t.Errorf("index body contains %q", unwanted)
		}
	}
}

func TestBrandColors(t *testing.T) {
	body := get(t, fixtureApp(t), "/").Body.String()
	for _, want := range []string{
		`content="#7CAF3C"`,
		`media="(prefers-color-scheme: dark) and (min-width: 600px)"`,
		`@media (prefers-color-scheme: dark) and (min-width: 600px)`,
		`--link: #7caf3c;`,
		`--link: #a8d46a;`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("index body does not contain %q", want)
		}
	}

	icon, err := fs.ReadFile(staticAssets, "static/favicon.svg")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(icon), `fill="#7caf3c"`) {
		t.Error("favicon does not use the brand green")
	}
}

func TestRecipe(t *testing.T) {
	w := get(t, fixtureApp(t), "/Det-fantastiska-brödet.md")

	if got, want := w.Code, http.StatusOK; got != want {
		t.Fatalf("w.Code = %d, want %d", got, want)
	}

	body := w.Body.String()
	for _, want := range []string{
		`<title>Recept: Det fantastiska brödet</title>`,
		`<h1 class="recipe-title">Det fantastiska brödet</h1>`,
		`<h2 class="site-title back"><a href="/">Recept</a></h2>`,
		"Ingredienser",
		`name="viewport"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("recipe body does not contain %q", want)
		}
	}
}

func TestHTTP(t *testing.T) {
	app := fixtureApp(t)

	for _, tt := range []struct {
		path string
		code int
	}{
		{"/", http.StatusOK},
		{"/Det-fantastiska-brödet.md", http.StatusOK},
		{"/content/bild.jpg", http.StatusOK},
		{"/favicon.ico", http.StatusOK},
		{"/favicon.svg", http.StatusOK},
		{"/apple-touch-icon.png", http.StatusOK},
		{"/sw.js", http.StatusOK},
		{"/saknas.md", http.StatusNotFound},
		{"/x/Det-fantastiska-brödet.md", http.StatusNotFound},
		{"/saknas.txt", http.StatusNotFound},
	} {
		t.Run(tt.path, func(t *testing.T) {
			if got := get(t, app, tt.path).Code; got != tt.code {
				t.Fatalf("code = %d, want %d", got, tt.code)
			}
		})
	}
}

// The snapshots were captured with goldmark-meta and goldmark-emoji.
// Numeric emoji entities and literal UTF-8 render identically in a browser,
// so normalise both sides before comparing.
func TestGoldenRendering(t *testing.T) {
	app, err := parseApp()
	if err != nil {
		t.Fatalf("parseApp() error = %v", err)
	}

	for path, recipe := range app.recipes {
		t.Run(path, func(t *testing.T) {
			want, err := os.ReadFile(filepath.Join("testdata", "golden", "html", path+".html"))
			if err != nil {
				t.Fatal(err)
			}

			gotHTML := html.UnescapeString(string(recipe.Data))
			wantHTML := html.UnescapeString(string(want))
			if gotHTML != wantHTML {
				t.Fatalf("rendered HTML changed:\n--- got ---\n%s\n--- want ---\n%s", gotHTML, wantHTML)
			}
		})
	}
}

func TestGoldenMeta(t *testing.T) {
	app, err := parseApp()
	if err != nil {
		t.Fatalf("parseApp() error = %v", err)
	}

	data, err := os.ReadFile(filepath.Join("testdata", "golden", "meta.json"))
	if err != nil {
		t.Fatal(err)
	}

	var want map[string]map[string]any
	if err := json.Unmarshal(data, &want); err != nil {
		t.Fatal(err)
	}

	got := make(map[string]map[string]any, len(app.recipes))
	for path, recipe := range app.recipes {
		got[path] = recipe.Meta
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("meta changed:\ngot  = %#v\nwant = %#v", got, want)
	}
}

func TestEmbeddedContent(t *testing.T) {
	app, err := parseApp()
	if err != nil {
		t.Fatalf("parseApp() error = %v", err)
	}

	if got, want := len(app.recipes), 6; got < want {
		t.Fatalf("len(app.recipes) = %d, want >=%d", got, want)
	}

	if got := get(t, app, "/").Code; got != http.StatusOK {
		t.Fatalf("index code = %d, want %d", got, http.StatusOK)
	}

	for path := range app.recipes {
		t.Run(path, func(t *testing.T) {
			w := get(t, app, "/"+path)
			if got, want := w.Code, http.StatusOK; got != want {
				t.Fatalf("code = %d, want %d", got, want)
			}
			if !strings.Contains(w.Body.String(), `<html lang="sv">`) {
				t.Fatal("recipe body is not a rendered page")
			}
		})
	}
}

func TestCacheHeaders(t *testing.T) {
	app := fixtureApp(t)

	if got, want := get(t, app, "/sw.js").Header().Get("Cache-Control"), "no-cache"; got != want {
		t.Fatalf("Cache-Control = %q, want %q", got, want)
	}

	if got, want := get(t, app, "/favicon.svg").Header().Get("Cache-Control"), "public, max-age=86400"; got != want {
		t.Fatalf("Cache-Control = %q, want %q", got, want)
	}
}
