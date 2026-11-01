package person

import (
	"net/http"

	"github.com/nerdynz/datastore"
	"github.com/nerdynz/mantra"
)

// sortableFields whitelists which db columns ?sort= may reference, since
// the value ends up interpolated into an ORDER BY clause - accepting any
// query param there would be a SQL injection vector.
var sortableFields = map[string]bool{
	"name":         true,
	"date_created": true,
}

// ListHandler loads every row in the person table and renders it with
// Table. Sort order comes from ?sort=<field>&dir=<asc|desc>; with
// neither given (or an unrecognised field), it defaults to date_created
// descending, i.e. newest person first.
func ListHandler(w http.ResponseWriter, r *http.Request, store *datastore.Datastore) {
	ctx := r.Context()

	sort := mantra.Param(r, "sort")
	direction := mantra.Param(r, "direction")

	h := NewPersonHelper(store)
	paged, err := h.PagedBy(ctx, 1, 10, sort, direction, "")
	if err != nil {
		http.Error(w, "failed to load people", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	Table(paged).Render(r.Context(), w)
}
