package access

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/nerdynz/datastore"
	"github.com/nerdynz/security"
)

// Key is skeleton's security.Key: sessions live in the datastore's cache under
// their token, and the token itself travels in the security package's
// "UserCookie" cookie (padlock falls back to reading it when GetAuthToken
// returns nothing).
type Key struct {
	store *datastore.Datastore
}

func NewKey(store *datastore.Datastore) *Key {
	return &Key{store: store}
}

func (k *Key) GetLogin(ctx context.Context, authToken string) (*security.SessionInfo, error) {
	blob, err := k.GetCacheValue(ctx, "", authToken)
	if err != nil {
		return nil, err
	}
	info := &security.SessionInfo{}
	if err := json.Unmarshal(blob, info); err != nil {
		return nil, err
	}
	return info, nil
}

func (k *Key) SetLogin(ctx context.Context, authToken string, info *security.SessionInfo, duration time.Duration) error {
	blob, err := json.Marshal(info)
	if err != nil {
		return err
	}
	return k.SetCacheValue(ctx, "", authToken, blob, duration)
}

func (k *Key) ExpireLoggedInUser(ctx context.Context, authToken string) error {
	return k.store.Cache.Del(ctx, authToken)
}

// DoLogin only supports logging in by ulid: the login code or password (see
// password.go) has already proven who the user is by the time padlock gets here.
func (k *Key) DoLogin(ctx context.Context, notAuthorizedUser *security.NotAuthorizedUser) (*security.SessionUser, error) {
	if notAuthorizedUser.ULID == "" {
		return nil, errors.New("login requires a person ulid")
	}
	user := &security.SessionUser{}
	err := k.store.One(ctx, user, `
		select person_ulid as ulid, name, username, email, role, initials, site_ulid
		from person where person_ulid = $1 limit 1
	`, notAuthorizedUser.ULID)
	if err != nil || user.ULID == "" {
		return nil, errors.New("failed to login, invalid user")
	}
	return user, nil
}

func (k *Key) SetCacheValue(ctx context.Context, userkey string, key string, value []byte, duration time.Duration) error {
	return k.store.Cache.SetBytes(ctx, userkey+key, value, duration)
}

func (k *Key) GetCacheValue(ctx context.Context, userkey string, key string) ([]byte, error) {
	val, err := k.store.Cache.GetBytes(ctx, userkey+key)
	if err != nil {
		return nil, errors.New("value not set")
	}
	return val, nil
}

// GetAuthToken returns nothing so padlock carries on to its own cookie lookup
func (k *Key) GetAuthToken(req *http.Request) (string, error) {
	return "", nil
}

// GetSites lists the sites a person with this email belongs to. Padlock fails
// the whole login if this errors, so a broken lookup just means no sites.
func (k *Key) GetSites(ctx context.Context, email string) ([]*security.Site, error) {
	sites, err := sitesForEmail(ctx, k.store, email)
	if err != nil {
		slog.Error("access: couldn't load sites", "error", err, "email", email)
		return []*security.Site{}, nil
	}
	return sites, nil
}

// sitesForEmail names each site from the site table when there is one, and
// otherwise (no table, or no matching rows in it) falls back to the person
// rows alone, giving sites without names.
func sitesForEmail(ctx context.Context, store *datastore.Datastore, email string) ([]*security.Site, error) {
	sites := make([]*security.Site, 0)
	err := store.Select(ctx, &sites, `
		select distinct s.site_ulid, s.name from site s
		join person p on s.site_ulid = p.site_ulid
		where lower(p.email) = lower($1)
		order by s.name
	`, email)
	if err == nil && len(sites) > 0 {
		return sites, nil
	}
	sites = sites[:0]
	err = store.Select(ctx, &sites, `
		select distinct site_ulid, '' as name from person
		where lower(email) = lower($1) and site_ulid <> ''
	`, email)
	return sites, err
}
