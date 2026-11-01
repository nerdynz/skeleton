package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/nerdynz/datastore"
	"github.com/nerdynz/mantra"
	"github.com/nerdynz/skeleton/access"
	"github.com/nerdynz/skeleton/people"
	"github.com/nerdynz/skeleton/rpc/image"
	"github.com/nerdynz/skeleton/rpc/person"
	"github.com/nerdynz/skeleton/views"
)

// validate is safe for concurrent use and caches struct metadata, so a
// single package-level instance is the intended usage per the validator
// docs rather than constructing one per request.
var validate = validator.New()

// personInput mirrors the /people form fields for validation purposes.
// Age is a pointer so validator's "required" tag can distinguish a blank
// field (nil) from an explicit age of 0, which a plain int can't do.
type personInput struct {
	Name        string `validate:"required,email"`
	Age         *int   `validate:"required,gte=0,lte=130"`
	Gender      string `validate:"required"`
	DateOfBirth string `validate:"required,datetime=2006-01-02"`
	Birthplace  string `validate:"required"`
}

func registerRoutes(r *mantra.CustomRouter, store *datastore.Datastore) {
	r.GET("/login", access.LoginPageHandler, mantra.OPEN)
	r.POST("/login/code", access.SendCodeHandler, mantra.OPEN)
	r.POST("/login", access.LoginHandler, mantra.OPEN)
	r.POST("/logout", access.LogoutHandler, mantra.OPEN)

	// landing pages stay public
	r.GET("/testpiku", testPikuHandler, mantra.OPEN)
	r.GET("/project", projectHandler, mantra.OPEN)
	r.GET("/theme/toggle", themeToggleHandler, mantra.OPEN)

	// the app itself needs a login (access.RequireLogin rather than
	// mantra.SECURE, which answers with a 403 page instead of sending you to /login)
	r.GET("/", access.RequireLogin(homeHandler), mantra.OPEN)
	r.GET("/bla", access.RequireLogin(blaHandler), mantra.OPEN)

	r.GET("/table", access.RequireLogin(tableHandler), mantra.OPEN)

	r.GET("/people/new", access.RequireLogin(personFormHandler), mantra.OPEN)
	r.POST("/people", access.RequireLogin(createPersonHandler), mantra.OPEN)
	r.GET("/people/all", access.RequireLogin(person.ListHandler), mantra.OPEN)

	// image upload, used by satchel's <image-upload> element on the home page (see images.go)
	r.POST("/image", access.RequireLogin(uploadImageHandler), mantra.OPEN)
	r.GET("/image/:ulid", access.RequireLogin(getImageHandler), mantra.OPEN)
	r.DELETE("/image/:ulid", access.RequireLogin(deleteImageHandler), mantra.OPEN)
	r.Twirp(image.NewServer(store), mantra.SECURE)

	r.Mux.Get("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("assets"))))
	r.Mux.Get("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(uploadFolder))))
}

func homeHandler(w http.ResponseWriter, r *http.Request, store *datastore.Datastore) {
	w.WriteHeader(http.StatusOK)
	views.Home().Render(r.Context(), w)
}

func blaHandler(w http.ResponseWriter, r *http.Request, store *datastore.Datastore) {
	w.WriteHeader(http.StatusOK)
	views.Bla().Render(r.Context(), w)
}

func testPikuHandler(w http.ResponseWriter, r *http.Request, store *datastore.Datastore) {
	w.WriteHeader(http.StatusOK)
	views.TestPiku().Render(r.Context(), w)
}

// projectHandler serves the portfolio page. The filter pills request it via
// htmx, in which case only the banner + grid section is rendered for the
// swap; a plain visit (or a filtered URL opened directly) gets the full page.
func projectHandler(w http.ResponseWriter, r *http.Request, store *datastore.Datastore) {
	filter := views.ProjectFilter(r.URL.Query().Get("filter"))

	w.WriteHeader(http.StatusOK)
	if views.IsHTMXRequest(r.Context()) {
		views.ProjectsSection(filter).Render(r.Context(), w)
		return
	}
	views.Projects(filter).Render(r.Context(), w)
}

func themeToggleHandler(w http.ResponseWriter, r *http.Request, store *datastore.Datastore) {
	next := "dark"
	if views.Theme(r.Context()) == "dark" {
		next = "light"
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "theme",
		Value:    next,
		Path:     "/",
		MaxAge:   31536000,
		SameSite: http.SameSiteLaxMode,
		HttpOnly: true,
	})

	redirectTo := r.Header.Get("HX-Current-URL")
	if redirectTo == "" {
		redirectTo = "/"
	}
	w.Header().Set("HX-Redirect", redirectTo)
	w.WriteHeader(http.StatusOK)
}

// tableHandler serves the people table. Visiting /table (no page param)
// renders the full page with the first 100 rows. The lazy-load trigger on
// the last row of each page requests /table?page=N explicitly, which
// renders just that page's <tr> rows so htmx can append them in place.
func tableHandler(w http.ResponseWriter, r *http.Request, store *datastore.Datastore) {
	rowsOnly := r.URL.Query().Has("page")
	page := pageParam(r)
	items, _, totalPages := people.Page(page, people.PageSize)

	w.WriteHeader(http.StatusOK)
	if rowsOnly {
		views.TableRows(items, page, totalPages).Render(r.Context(), w)
		return
	}
	views.Table(items, page, totalPages).Render(r.Context(), w)
}

func personFormHandler(w http.ResponseWriter, r *http.Request, store *datastore.Datastore) {
	w.WriteHeader(http.StatusOK)
	views.PersonFormPage().Render(r.Context(), w)
}

// createPersonHandler validates and adds a new person, then re-renders the
// (now cleared) form. On success it sets an HX-Trigger header carrying a
// "showToast" event (rendered as a toast by assets/js/toast.js) and a
// "personAdded" event (closes the add-person modal, see assets/js/modal.js).
func createPersonHandler(w http.ResponseWriter, r *http.Request, store *datastore.Datastore) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	ageRaw := strings.TrimSpace(r.FormValue("age"))
	var age *int
	if v, err := strconv.Atoi(ageRaw); err == nil {
		age = &v
	}

	form := personInput{
		Name:        strings.TrimSpace(r.FormValue("name")),
		Age:         age,
		Gender:      r.FormValue("gender"),
		DateOfBirth: r.FormValue("dateOfBirth"),
		Birthplace:  strings.TrimSpace(r.FormValue("birthplace")),
	}

	input := people.Person{
		Name:        form.Name,
		Gender:      form.Gender,
		DateOfBirth: form.DateOfBirth,
		Birthplace:  form.Birthplace,
	}
	if age != nil {
		input.Age = *age
	}

	if err := validate.Struct(form); err != nil {
		w.WriteHeader(http.StatusOK)
		views.PersonForm(input, views.ToSaneErrors(err)).Render(r.Context(), w)
		return
	}

	people.Add(input)

	trigger, _ := json.Marshal(map[string]any{
		"showToast": map[string]string{
			"message": "Person added",
			"level":   "success",
		},
		"personAdded": true,
	})
	w.Header().Set("HX-Trigger", string(trigger))
	w.WriteHeader(http.StatusOK)
	views.PersonForm(people.Person{}, nil).Render(r.Context(), w)
}

func pageParam(r *http.Request) int {
	page := 1
	if v := r.URL.Query().Get("page"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 {
			page = p
		}
	}
	return page
}
