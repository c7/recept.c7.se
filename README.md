# <https://recept.c7.se> 🥘

Phone-first recipe site. Recipes are Markdown files with frontmatter,
embedded into the Go binary and rendered with
[goldmark](https://github.com/yuin/goldmark). Goldmark core is the only
external dependency: frontmatter and the emoji shortcodes used here are
handled by the local `internal/markdown` package.

## Develop

```sh
make run        # http://localhost:8284
make check      # go vet + go test + gofmt check
make build      # bin/recept.c7.se
```

Set `PORT` to override the default port. Everything under `content/` is
embedded at build time, so restart the server after editing a recipe.

## Add a recipe

Create `content/<name>.md` with frontmatter:

```yaml
---
Titel: Kanelbullar
Beskrivning: Kort beskrivning som används vid delning
Taggar:
    - bröd
    - sött
Bild: /content/kanelbullar.jpg   # valfritt
Länk: https://...                # valfritt, källa
Olistad: true                    # valfritt, dölj på startsidan
---
```

Use `## Ingredienser` and `## Gör så här` headings, `-` lists for
ingredients and numbered lists for steps. The GitHub-style emoji shortcodes
already used in the recipes (`:salt:`, `:milk_glass:` and so on) work. Put
images in `content/` and reference them as `/content/<file>`.

The supported subset is intentionally small: headings, lists, paragraphs,
bold, italic, links and emoji shortcodes. Other Markdown constructs are not
needed by these recipes and are not promised to render correctly.

## Deploy (Dokku)

Buildpack-based deploy. `Procfile` starts `bin/recept.c7.se` and Dokku
injects `PORT` (default internal port 5000), which the app binds to.

```sh
git remote add dokku dokku@<host>:recept.c7.se
git push dokku main
```

`app.json` defines a readiness check on `/` that also verifies the page
contains "Recept". Recommended server-side settings:

```sh
dokku checks:report recept.c7.se
dokku checks:set recept.c7.se wait-to-retire 30
dokku letsencrypt:set --global email <email>
dokku letsencrypt:enable recept.c7.se
dokku letsencrypt:cron-job --add
```

The app handles `SIGTERM` and drains connections gracefully, so deploys are
zero-downtime. A service worker caches pages network-first for offline use
in the kitchen; it only registers over HTTPS.
