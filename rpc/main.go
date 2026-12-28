package main

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github.com/cschleiden/go-workflows/backend"
	pgbk "github.com/cschleiden/go-workflows/backend/postgres"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the pgx database/sql driver
	"github.com/nerdynz/datastore"
	"github.com/nerdynz/mantra"
	"github.com/nerdynz/media"
	"github.com/nerdynz/security"
	"github.com/nerdynz/skeleton/rpc/access"
	"github.com/nerdynz/trove"
)

func main() {
	settings := trove.Load()
	slog.SetDefault(mantra.TintedLogger(settings.IsDevelopment()))
	defer initSentry(settings)()

	store := datastore.New(settings, access.NewCache(settings.Get("REDIS_URL")), nil)
	security.RegisterKey(access.NewKey(store))

	// uploads (see ../media docs/uploads.md). image processing runs as a go-workflows job in its
	// own database (WORKFLOW_DATABASE_URL), whose tables go-workflows migrates itself. it can't
	// share the app's database: both track migrations in schema_migrations
	var workflows backend.Backend
	if workflowURL := settings.Get("WORKFLOW_DATABASE_URL"); workflowURL != "" {
		wdb, err := sql.Open("pgx", workflowURL)
		if err != nil {
			slog.Error("workflow database unavailable", "err", err)
			os.Exit(1)
		}
		defer wdb.Close()
		b := pgbk.NewPostgresBackendWithDB(wdb)
		if err := b.Migrate(); err != nil {
			slog.Error("workflow database migration failed", "err", err)
			os.Exit(1)
		}
		workflows = b
	} else {
		slog.Warn("WORKFLOW_DATABASE_URL isn't set; image processing runs in a goroutine and is lost if the server restarts")
	}
	mediaSvc, err := media.New(media.Config{
		DB:        store.Pool,
		Site:      sessionSite,
		Workflows: workflows,
		Queue:     "skeleton", // AI:NOTE ask the user what the queue should be
	})
	if err != nil {
		slog.Error("uploads unavailable", "err", err)
		os.Exit(1)
	}

	router := mantra.Router(store)
	registerRoutes(router, store, mediaSvc)

	n := mantra.New(slog.Default())
	n.UseHandler(withSentry(router.Mux))

	n.Run(":9095")
}

// sessionSite scopes uploads to the logged in user's site; anyone else gets a 401 from media
func sessionSite(r *http.Request) (string, error) {
	padlock, err := security.New(r)
	if err != nil || !padlock.IsLoggedIn() {
		return "", errors.New("not logged in")
	}
	return padlock.SiteULID()
}
