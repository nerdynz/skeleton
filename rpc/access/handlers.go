package access

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/nerdynz/datastore"
	"github.com/nerdynz/mantra"
	"github.com/nerdynz/security"
)

// cookieName is the security package's default token cookie, which padlock
// reads the session token from
const cookieName = "UserCookie"

// sessionUser is what the spa sees of the logged in user (see spa/src/access/access.store.ts)
type sessionUser struct {
	Ulid     string `json:"ulid"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Initials string `json:"initials"`
	SiteUlid string `json:"siteUlid"`
}

type site struct {
	SiteUlid string `json:"siteUlid"`
	Name     string `json:"name"`
}

// loginRequest is what the spa's login screen posts at each step
type loginRequest struct {
	Email    string `json:"email"`
	SiteUlid string `json:"siteUlid"`
	Code     string `json:"code"`
	Password string `json:"password"`
	Resend   bool   `json:"resend"`
}

// loginStep answers the email step. Sites is only filled in once the email
// turns out to belong to more than one site, so the spa can ask which.
type loginStep struct {
	CodeSent  bool   `json:"codeSent"`
	SiteUlid  string `json:"siteUlid"`
	Sites     []site `json:"sites"`
	Error     string `json:"error,omitempty"`
	SiteError string `json:"siteError,omitempty"`
	Notice    string `json:"notice,omitempty"`
}

// RequireLogin wraps a handler so it only runs for a logged in user, putting
// the user on the context under "User". Anyone else gets a 401, which the spa
// answers by sending them to its login screen.
func RequireLogin(fn mantra.CustomHandlerFunc) mantra.CustomHandlerFunc {
	return func(w http.ResponseWriter, r *http.Request, store *datastore.Datastore) {
		user := loggedInUser(r)
		if user == nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Not logged in"})
			return
		}
		ctx := context.WithValue(r.Context(), "User", user)
		fn(w, r.WithContext(ctx), store)
	}
}

// SessionHandler is the logged in user and the sites their email can log in
// to, or a 401 when nobody is
func SessionHandler(w http.ResponseWriter, r *http.Request, store *datastore.Datastore) {
	user := loggedInUser(r)
	if user == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Not logged in"})
		return
	}
	sites, err := sitesForEmail(r.Context(), store, user.Email)
	if err != nil {
		slog.Error("SessionHandler: couldn't load sites", "error", err)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user":  toSessionUser(user),
		"sites": toSites(sites),
	})
}

// SendCodeHandler emails a login code, asking which site to log in to first
// when the email belongs to more than one. It's also the code step's
// "send a new code".
func SendCodeHandler(w http.ResponseWriter, r *http.Request, store *datastore.Datastore) {
	req := decodeLogin(r)
	step := loginStep{SiteUlid: req.SiteUlid, Sites: []site{}}
	if req.Email == "" {
		step.Error = "Enter your email"
		writeJSON(w, http.StatusUnprocessableEntity, step)
		return
	}

	// the code isn't tied to a site, but logging in with it is
	sites, err := sitesForEmail(r.Context(), store, req.Email)
	if err != nil {
		slog.Error("SendCodeHandler: couldn't load sites", "error", err)
	}
	step.Sites = toSites(sites)
	if !hasSite(sites, step.SiteUlid) {
		step.SiteUlid = ""
	}
	if len(sites) == 1 {
		step.SiteUlid = sites[0].SiteULID
	}
	if len(sites) > 1 && step.SiteUlid == "" {
		step.SiteError = "Pick a site"
		writeJSON(w, http.StatusUnprocessableEntity, step)
		return
	}

	if err := RequestCode(r.Context(), store, req.Email); err != nil {
		step.Error = err.Error()
		writeJSON(w, http.StatusUnprocessableEntity, step)
		return
	}
	if req.Resend {
		step.Notice = "We've sent you a new code."
	}
	step.CodeSent = true
	writeJSON(w, http.StatusOK, step)
}

// PasswordLoginHandler logs the user in with their email and password. When the password works
// for the email on more than one site, it answers with those sites to pick from first, like the
// code's email step.
func PasswordLoginHandler(w http.ResponseWriter, r *http.Request, store *datastore.Datastore) {
	req := decodeLogin(r)
	step := loginStep{SiteUlid: req.SiteUlid, Sites: []site{}}
	if req.Email == "" || req.Password == "" {
		step.Error = "Enter your email and password"
		writeJSON(w, http.StatusUnprocessableEntity, step)
		return
	}

	matches, err := checkPassword(r.Context(), store, req.Email, req.Password)
	if err != nil {
		if !errors.Is(err, ErrInvalidPassword) {
			slog.Error("PasswordLoginHandler: couldn't check the password", "error", err)
		}
		step.Error = ErrInvalidPassword.Error()
		writeJSON(w, http.StatusUnprocessableEntity, step)
		return
	}

	// only offer the sites the password worked for
	sites, err := sitesForEmail(r.Context(), store, req.Email)
	if err != nil {
		slog.Error("PasswordLoginHandler: couldn't load sites", "error", err)
	}
	matched := make([]*security.Site, 0, len(matches))
	for _, s := range sites {
		for _, m := range matches {
			if s.SiteULID == m.SiteUlid {
				matched = append(matched, s)
				break
			}
		}
	}
	step.Sites = toSites(matched)

	ulid := ""
	for _, m := range matches {
		if len(matches) == 1 || m.SiteUlid == req.SiteUlid {
			ulid = m.PersonUlid
			break
		}
	}
	if ulid == "" {
		step.SiteUlid = ""
		step.SiteError = "Pick a site"
		writeJSON(w, http.StatusUnprocessableEntity, step)
		return
	}

	if !logIn(w, r, store, ulid) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Couldn't log you in, try again"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// LoginHandler checks the code and logs the user in to the chosen site
func LoginHandler(w http.ResponseWriter, r *http.Request, store *datastore.Datastore) {
	req := decodeLogin(r)
	if err := UseCode(r.Context(), store, req.Email, req.Code); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	ulid, err := personUlid(r.Context(), store, req.Email, req.SiteUlid)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": ErrInvalidCode.Error()})
		return
	}

	if !logIn(w, r, store, ulid) {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Couldn't log you in, try again"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// logIn starts a session for the person, whichever way they proved who they are, and sets its
// cookie. false means it couldn't (already logged).
func logIn(w http.ResponseWriter, r *http.Request, store *datastore.Datastore, ulid string) bool {
	padlock := security.NewFromContext(r.Context())
	info, err := padlock.LoginWithULID(ulid)
	if err != nil {
		slog.Error("access: login failed", "error", err)
		return false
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
	return true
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
	w.WriteHeader(http.StatusNoContent)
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

func decodeLogin(r *http.Request) loginRequest {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Warn("access: couldn't decode the login request", "error", err)
	}
	req.Email = strings.TrimSpace(req.Email)
	req.Code = strings.TrimSpace(req.Code)
	return req
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("access: couldn't write the response", "error", err)
	}
}

func toSessionUser(user *security.SessionUser) sessionUser {
	return sessionUser{
		Ulid:     user.ULID,
		Name:     user.Name,
		Username: user.Username,
		Email:    user.Email,
		Role:     user.Role,
		Initials: user.Initials,
		SiteUlid: user.SiteULID,
	}
}

func toSites(sites []*security.Site) []site {
	out := make([]site, 0, len(sites))
	for _, s := range sites {
		name := s.Name
		if name == "" {
			name = s.SiteULID
		}
		out = append(out, site{SiteUlid: s.SiteULID, Name: name})
	}
	return out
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
