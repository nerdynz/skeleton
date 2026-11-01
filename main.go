package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	pgbk "github.com/cschleiden/go-workflows/backend/postgres"
	"github.com/cschleiden/go-workflows/client"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/nerdynz/datastore"
	"github.com/nerdynz/mantra"
	"github.com/nerdynz/security"
	"github.com/nerdynz/skeleton/access"
	"github.com/nerdynz/skeleton/rpc/workflows"
	"github.com/nerdynz/trove"
)

func main() {
	settings := trove.Load()
	slog.SetDefault(mantra.TintedLogger(settings.IsDevelopment()))

	store := datastore.New(settings, access.NewCache(settings.Get("REDIS_URL")), nil)
	security.RegisterKey(access.NewKey(store))

	// images are scoped to the one site in SITE_ULID (see siteMiddleware)
	siteUlid := settings.Get("SITE_ULID")
	if siteUlid == "" {
		slog.Warn("SITE_ULID isn't set; image uploads won't be scoped to a site")
	}

	if err := os.MkdirAll(uploadFolder, 0o755); err != nil {
		slog.Error("couldn't create the upload folder", "folder", uploadFolder, "err", err)
	}

	// image processing runs as a go-workflows job, persisted in postgres alongside everything else
	db := stdlib.OpenDBFromPool(store.Pool)
	defer db.Close()
	b := pgbk.NewPostgresBackendWithDB(db)
	defer b.Close()
	wfc = client.New(b)
	workflows.InitImageProcessingWorkflow(b, store)

	router := mantra.Router(store)
	registerRoutes(router, store)

	n := mantra.New(slog.Default())
	n.UseFunc(htmxMiddleware)
	n.UseFunc(themeMiddleware)
	n.UseFunc(pathMiddleware)
	n.UseFunc(siteMiddleware(siteUlid))
	n.UseHandler(router.Mux)

	n.Run(":9095")
}

func htmxMiddleware(w http.ResponseWriter, r *http.Request, next http.HandlerFunc) {
	isHTMX := r.Header.Get("HX-Request") == "true"
	ctx := context.WithValue(r.Context(), "Is-HX-Request", isHTMX)
	next(w, r.WithContext(ctx))
}

func themeMiddleware(w http.ResponseWriter, r *http.Request, next http.HandlerFunc) {
	theme := "light"
	if cookie, err := r.Cookie("theme"); err == nil && cookie.Value != "" {
		theme = cookie.Value
	}
	ctx := context.WithValue(r.Context(), "Theme", theme)
	next(w, r.WithContext(ctx))
}

func pathMiddleware(w http.ResponseWriter, r *http.Request, next http.HandlerFunc) {
	ctx := context.WithValue(r.Context(), "Path", r.URL.Path)
	next(w, r.WithContext(ctx))
}

// siteMiddleware sets "site_ulid", which the generated rpc helpers read to scope their queries
func siteMiddleware(siteUlid string) func(http.ResponseWriter, *http.Request, http.HandlerFunc) {
	return func(w http.ResponseWriter, r *http.Request, next http.HandlerFunc) {
		ctx := context.WithValue(r.Context(), "site_ulid", siteUlid)
		next(w, r.WithContext(ctx))
	}
}

func siteULID(ctx context.Context) string {
	siteUlid, _ := ctx.Value("site_ulid").(string)
	return siteUlid
}
