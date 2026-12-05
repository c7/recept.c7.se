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

//go:embed views.html
var viewsFS embed.FS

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
	case serveErr := <-errs:
		if errors.Is(serveErr, http.ErrServerClosed) {
			return nil
		}
		return serveErr
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if shutdownErr := server.Shutdown(shutdownCtx); shutdownErr != nil {
			return shutdownErr
		}
		serveErr := <-errs
		if errors.Is(serveErr, http.ErrServerClosed) {
			return nil
		}
		return serveErr
	}
}

func parseRecipes(contentFS fs.FS) ([]Recipe, error) {
	recipes := []Recipe{}

	return recipes, fs.WalkDir(contentFS, ".",
		func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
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

var views = template.Must(template.ParseFS(viewsFS, "views.html"))
