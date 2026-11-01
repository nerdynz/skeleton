package access

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/nerdynz/datastore"
	"github.com/nerdynz/mantra"
	"github.com/nerdynz/security"
	"github.com/nerdynz/skeleton/views"
)

// cookieName is the security package's default token cookie, which padlock
// reads the session token from
const cookieName = "UserCookie"

// RequireLogin wraps a handler so it only runs for a logged in user, putting
// the user on the context for views.CurrentUser. Anyone else is sent to
// /login, which brings them back here afterwards.
func RequireLogin(fn mantra.CustomHandlerFunc) mantra.CustomHandlerFunc {
	return func(w http.ResponseWriter, r *http.Request, store *datastore.Datastore) {
		user := loggedInUser(r)
		if user == nil {
			redirect(w, r, "/login?next="+url.QueryEscape(returnPath(r)))
			return
		}
		ctx := context.WithValue(r.Context(), "User", user)
		fn(w, r.WithContext(ctx), store)
	}
}

// LoginPageHandler shows the email step of the login
func LoginPageHandler(w http.ResponseWriter, r *http.Request, store *datastore.Datastore) {
	next := safeNext(r.URL.Query().Get("next"))
	if loggedInUser(r) != nil {
		redirect(w, r, next)
		return
	}
	render(w, r, false, views.LoginForm{Next: next})
}

// SendCodeHandler emails a login code, asking which site to log in to first
// when the email belongs to more than one. It's also the code step's
// "send a new code".
func SendCodeHandler(w http.ResponseWriter, r *http.Request, store *datastore.Datastore) {
	form := formFromRequest(r)
	if form.Email == "" {
		form.Error = "Enter your email"
		render(w, r, false, form)
		return
	}

	// the code isn't tied to a site, but logging in with it is
	sites, err := sitesForEmail(r.Context(), store, form.Email)
	if err != nil {
		slog.Error("SendCodeHandler: couldn't load sites", "error", err)
	}
	form.Sites = sites
	if !hasSite(sites, form.SiteUlid) {
		form.SiteUlid = ""
	}
	if len(sites) == 1 {
		form.SiteUlid = sites[0].SiteULID
	}
	if len(sites) > 1 && form.SiteUlid == "" {
		form.SiteError = "Pick a site"
		render(w, r, false, form)
		return
	}

	if err := RequestCode(r.Context(), store, form.Email); err != nil {
		form.Error = err.Error()
		render(w, r, false, form)
		return
	}
	if r.FormValue("resend") != "" {
		form.Notice = "We've sent you a new code."
	}
	render(w, r, true, form)
}

// LoginHandler checks the code and logs the user in to the chosen site
func LoginHandler(w http.ResponseWriter, r *http.Request, store *datastore.Datastore) {
	form := formFromRequest(r)
	if err := UseCode(r.Context(), store, form.Email, r.FormValue("code")); err != nil {
		form.Error = err.Error()
		render(w, r, true, form)
		return
	}
	ulid, err := personUlid(r.Context(), store, form.Email, form.SiteUlid)
	if err != nil {
		form.Error = ErrInvalidCode.Error()
		render(w, r, true, form)
		return
	}

	padlock := security.NewFromContext(r.Context())
	info, err := padlock.LoginWithULID(ulid)
	if err != nil {
		slog.Error("LoginHandler: login failed", "error", err)
		form.Error = "Couldn't log you in, try again"
		render(w, r, true, form)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    info.Token,
		Path:     "/",
		Expires:  info.Expiration,
		HttpOnly: true,
		Secure:   store.Settings.IsProduction(),
		SameSite: http.SameSiteLaxMode,
	})
	redirect(w, r, form.Next)
}

func LogoutHandler(w http.ResponseWriter, r *http.Request, store *datastore.Datastore) {
	if padlock, err := security.New(r); err == nil {
		if _, err := padlock.Logout(r.Context()); err != nil {
			slog.Warn("LogoutHandler: no session to expire", "error", err)
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	redirect(w, r, "/login")
}

func loggedInUser(r *http.Request) *security.SessionUser {
	padlock, err := security.New(r)
	if err != nil {
		return nil
	}
	user, _, err := padlock.LoggedInUser()
	if err != nil {
		return nil
	}
	return user
}

func formFromRequest(r *http.Request) views.LoginForm {
	return views.LoginForm{
		Email:    strings.TrimSpace(r.FormValue("email")),
		SiteUlid: r.FormValue("site_ulid"),
		Next:     safeNext(r.FormValue("next")),
	}
}

// render swaps just the step for htmx, and serves the whole page otherwise
// so the forms still work without javascript
func render(w http.ResponseWriter, r *http.Request, codeSent bool, form views.LoginForm) {
	w.WriteHeader(http.StatusOK)
	if views.IsHTMXRequest(r.Context()) {
		views.LoginStep(codeSent, form).Render(r.Context(), w)
		return
	}
	views.LoginPage(codeSent, form).Render(r.Context(), w)
}

func redirect(w http.ResponseWriter, r *http.Request, to string) {
	if views.IsHTMXRequest(r.Context()) {
		w.Header().Set("HX-Redirect", to)
		w.WriteHeader(http.StatusOK)
		return
	}
	http.Redirect(w, r, to, http.StatusSeeOther)
}

// returnPath is where to come back to after logging in. For htmx requests
// that's the page the user was on, not the fragment it was fetching.
func returnPath(r *http.Request) string {
	if views.IsHTMXRequest(r.Context()) {
		if u, err := url.Parse(r.Header.Get("HX-Current-URL")); err == nil && u.Path != "" {
			return u.RequestURI()
		}
	}
	return r.URL.RequestURI()
}

// safeNext only allows paths on this site, so ?next= can't bounce a fresh
// login off to somewhere else
func safeNext(next string) string {
	if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.HasPrefix(next, "/\\") || strings.HasPrefix(next, "/login") {
		return "/"
	}
	return next
}

func hasSite(sites []*security.Site, siteUlid string) bool {
	if siteUlid == "" {
		return false
	}
	for _, site := range sites {
		if site.SiteULID == siteUlid {
			return true
		}
	}
	return false
}
