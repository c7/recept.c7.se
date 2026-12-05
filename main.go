package main

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/c7/recept.c7.se/internal/markdown"
)

//go:embed all:content
var content embed.FS

//go:embed static
var staticAssets embed.FS

const defaultPort = "8284"

func main() {
	if err := run(getPort(os.Getenv)); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func getPort(getenv func(string) string) string {
	if port := getenv("PORT"); port != "" {
		return port
	}

	return defaultPort
}

func run(port string) error {
	app, err := parseApp()
	if err != nil {
		return err
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           app,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errs := make(chan error, 1)
	go func() {
		fmt.Fprintf(os.Stderr, "Listening on http://0.0.0.0:%s\n", port)
		errs <- server.ListenAndServe()
	}()

	select {
	case err := <-errs:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return err
		}
		err = <-errs
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func parseRecipes(contentFS fs.FS) ([]Recipe, error) {
	recipes := []Recipe{}

	return recipes, fs.WalkDir(contentFS, ".",
		func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if d.Type().IsRegular() && strings.HasSuffix(path, ".md") {
				source, err := fs.ReadFile(contentFS, path)
				if err != nil {
					return err
				}

				doc, err := markdown.Parse(source)
				if err != nil {
					return err
				}

				recipes = append(recipes, Recipe{
					Path: path,
					Data: template.HTML(doc.HTML),
					Meta: doc.Meta,
				})
			}

			return nil
		},
	)
}

type Recipe struct {
	Path string
	Meta map[string]any
	Data template.HTML
}

func parseApp() (*App, error) {
	contentFS, err := fs.Sub(content, "content")
	if err != nil {
		return nil, err
	}

	staticFS, err := fs.Sub(staticAssets, "static")
	if err != nil {
		return nil, err
	}

	recipes, err := parseRecipes(contentFS)
	if err != nil {
		return nil, err
	}

	return NewApp(recipes, contentFS, staticFS), nil
}

func NewApp(recipes []Recipe, contentFS, staticFS fs.FS) *App {
	byPath := make(map[string]Recipe, len(recipes))
	for _, recipe := range recipes {
		byPath[recipe.Path] = recipe
	}

	return &App{
		recipes: byPath,
		content: http.StripPrefix("/content/", http.FileServer(http.FS(contentFS))),
		static:  withCacheHeaders(http.FileServer(http.FS(staticFS))),
	}
}

func withCacheHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/sw.js" {
			w.Header().Set("Cache-Control", "no-cache")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=86400")
		}
		next.ServeHTTP(w, r)
	})
}

type App struct {
	recipes map[string]Recipe
	content http.Handler
	static  http.Handler
}

func (app *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/":
		app.index(w, r)
	case strings.HasPrefix(r.URL.Path, "/content/"):
		app.content.ServeHTTP(w, r)
	case strings.HasSuffix(r.URL.Path, ".md"):
		app.recipe(w, r)
	default:
		app.static.ServeHTTP(w, r)
	}
}

func render(w http.ResponseWriter, name string, data page) {
	var buf bytes.Buffer
	if err := views.ExecuteTemplate(&buf, name, data); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	buf.WriteTo(w)
}

func (app *App) index(w http.ResponseWriter, _ *http.Request) {
	listed := slices.Collect(func(yield func(Recipe) bool) {
		for _, recipe := range app.recipes {
			if unlisted, ok := recipe.Meta["Olistad"].(bool); ok && unlisted {
				continue
			}

			if !yield(recipe) {
				return
			}
		}
	})

	slices.SortFunc(listed, func(a, b Recipe) int {
		return strings.Compare(a.Path, b.Path)
	})

	render(w, "index", page{Recipes: listed})
}

func (app *App) recipe(w http.ResponseWriter, r *http.Request) {
	recipe, ok := app.recipes[strings.TrimPrefix(r.URL.Path, "/")]
	if !ok {
		http.NotFound(w, r)
		return
	}

	render(w, "recept", page{
		Title:       titleOf(recipe.Meta),
		Description: stringOf(recipe.Meta, "Beskrivning"),
		Image:       stringOf(recipe.Meta, "Bild"),
		Recipe:      recipe,
	})
}

func titleOf(meta map[string]any) string {
	return stringOf(meta, "Titel")
}

func stringOf(meta map[string]any, key string) string {
	value, _ := meta[key].(string)
	return value
}

type page struct {
	Title       string
	Description string
	Image       string
	Recipes     []Recipe
	Recipe      Recipe
}

var views = template.Must(template.New("views").Parse(`{{define "head"}}<!DOCTYPE html>
<html lang="sv">
<head>
	<meta charset="utf-8">
	<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
	<meta name="theme-color" content="#7CAF3C">
	<meta name="theme-color" content="#161616" media="(prefers-color-scheme: dark) and (min-width: 600px)">
	<meta name="color-scheme" content="light dark">
	<meta name="apple-mobile-web-app-capable" content="yes">
	<meta name="apple-mobile-web-app-title" content="Recept">
	<meta name="description" content="{{.Description}}">
	<meta property="og:type" content="website">
	<meta property="og:title" content="{{if .Title}}Recept: {{.Title}}{{else}}Recept{{end}}">
	<meta property="og:description" content="{{.Description}}">
	{{- if .Image}}
	<meta property="og:image" content="{{.Image}}">
	{{- end}}
	<title>{{if .Title}}Recept: {{.Title}}{{else}}Recept{{end}}</title>
	<link rel="icon" href="/favicon.svg" type="image/svg+xml">
	<link rel="alternate icon" href="/favicon.ico" sizes="any">
	<link rel="apple-touch-icon" href="/apple-touch-icon.png">
	<script>
		if ('serviceWorker' in navigator) {
			addEventListener('load', function () {
				navigator.serviceWorker.register('/sw.js').catch(function () {});
			});
		}
	</script>
	<style>
		:root {
			color-scheme: light;
			--bg: #ffffff;
			--fg: #161616;
			--link: #7caf3c;
			--link-hover: #000000;
		}
		@media (prefers-color-scheme: dark) and (min-width: 600px) {
			:root {
				color-scheme: dark;
				--bg: #141414;
				--fg: rgb(230, 230, 228);
				--link: #a8d46a;
				--link-hover: #ffffff;
			}
		}
		*, *::before, *::after { box-sizing: border-box; }
		body {
			margin: 0;
			padding: env(safe-area-inset-top) env(safe-area-inset-right) env(safe-area-inset-bottom) env(safe-area-inset-left);
			background: var(--bg);
			color: var(--fg);
			font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
			/* Previously phones scaled a 980px layout viewport down; this is
			   the equivalent on-screen size with a correct viewport meta. */
			font-size: clamp(18px, 4.6dvw, 52px);
			line-height: 1.4;
			overflow-wrap: break-word;
		}
		main {
			width: min(100%, 1140px);
			margin-inline: auto;
			padding: 0 1rem 3rem;
		}
		h1, h2, h3 { line-height: 1.1; font-weight: 600; }
		h2 { font-size: 1.5em; margin: 1em 0 0; }
		h3 { margin: 0.5em 0 -0.5em; }
		a:link, a:visited { color: var(--link); text-decoration-thickness: clamp(1px, 0.03em, 3px); }
		a:hover { color: var(--link-hover); }
		a:active { color: var(--link); }
		:focus-visible { outline: 3px solid var(--link); outline-offset: 3px; }
		.site-title { font-size: 1.5em; margin: 1em 0 0.6em; line-height: 1.1; }
		.recipe-title { font-size: clamp(28px, 8.2dvw, 2em); margin: 0.6em 0; line-height: 1.1; }
		.recipes { list-style: none; padding: 0; margin: 0; }
		.recipes li { margin-bottom: 0.6em; }
		img { display: block; max-width: 100%; height: auto; }
		ul, ol { margin-top: 1em; }
		ul { list-style: none; padding-inline-start: 0; }
		li { margin-bottom: 1em; }
		li p { margin-top: 0; }
		li::marker { font-weight: 900; }
		em { font-weight: 300; }
		strong { font-weight: 600; }
		@media print {
			.back { display: none !important; }
			body { font-size: 12pt; }
			main { padding: 0; }
			li { break-inside: avoid; }
		}
	</style>
</head>
<body>{{end}}

{{define "index"}}{{template "head" .}}
	<main>
		<h1 class="site-title">Recept</h1>
		<ul class="recipes">
			{{- range .Recipes}}
			<li><h2 class="recipe-title"><a href="{{.Path}}">{{index .Meta "Titel"}}</a></h2></li>
			{{- end}}
		</ul>
	</main>
</body>
</html>{{end}}

{{define "recept"}}{{template "head" .}}
	<main>
		<h2 class="site-title back"><a href="/">Recept</a></h2>
		{{- if .Title}}
		<h1 class="recipe-title">{{.Title}}</h1>
		{{- end}}
		{{- if .Image}}
		<img src="{{.Image}}" alt="{{.Title}}" loading="lazy" decoding="async">
		{{- end}}
		{{.Recipe.Data}}
	</main>
</body>
</html>{{end}}`))
