package views

import (
	"context"
	"net/url"

	"github.com/a-h/templ"
	"github.com/nerdynz/security"
)

// CurrentUser is the logged in user that access.RequireLogin put on the
// context, or nil on pages that don't require a login.
func CurrentUser(ctx context.Context) *security.SessionUser {
	user, _ := ctx.Value("User").(*security.SessionUser)
	return user
}

// LoginForm is what the login steps post back and forth. Sites is only filled
// in once the email turns out to belong to more than one site.
type LoginForm struct {
	Email     string
	SiteUlid  string
	Sites     []*security.Site
	Next      string
	Error     string
	SiteError string
	Notice    string
}

func loginURL(next string) templ.SafeURL {
	return templ.SafeURL("/login?next=" + url.QueryEscape(next))
}

func siteLabel(site *security.Site) string {
	if site.Name != "" {
		return site.Name
	}
	return site.SiteULID
}
