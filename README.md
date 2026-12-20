# stevedylan.dev

![cover](./preview.jpg)

</br>

My personal website and digital garden for all my writing and interests. A Go rewrite of my long-running [Astro](https://astro.build) site, now compiled into a single self-contained binary with [templ](https://templ.guide), goldmark, chroma, and the Tailwind v4 standalone CLI. Most content is `prerendered` from an embedded route table, while some pages are server-rendered per request to pull live data from external services.

### Structure

```
go.stevedylan.dev/
├── assets/             # go:embed of the whole static tree (fonts, icons, images, JS, CSS)
│   └── static/
│       ├── blog-images/
│       ├── css/
│       ├── img/
│       ├── js/
│       └── audio/
├── cmd/
│   ├── site/           # entrypoint: -mode serve | build | dev
│   ├── parse-birds/    # eBird CSV → sightings JSON
│   └── send-webmentions/
├── content/
│   ├── page/           # standalone pages (collection)
│   └── post/           # blog posts (collection)
├── deploy/             # OpenRC init, site.env
├── internal/
│   ├── clients/        # HTTP clients for the andromeda services
│   ├── config/         # site metadata + service base URLs
│   ├── feed/           # RSS feeds and sitemap generation
│   ├── render/         # markdown pipeline: goldmark + chroma
│   ├── routes/         # static route table + content-derived routes
│   ├── server/         # router, static handler, dev SSE hub
│   ├── site/           # wiring: render pipeline → templ components
│   └── webmention/     # W3C webmention receiver (SQLite)
├── styles/             # tailwind.css source
├── ui/                 # templ templates: layout, components, pages
│   ├── components/
│   ├── data/           # menu links, socials, UI data
│   ├── layout/
│   └── pages/
├── Makefile            # tools, dev, build, deploy
└── go.mod
```

### Dynamic Pages

![diagram](./assets/static/blog-images/personal-site-structure.svg)

Dynamic pages fetch from small atomic services I run separately (see [andromeda.build](https://andromeda.build)) rather than bundling everything into one massive app.

## License

[MIT](LICENSE)
