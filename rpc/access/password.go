package access

import (
	"context"
	"crypto/subtle"
	"errors"
	"log/slog"
	"strings"

	"github.com/nerdynz/datastore"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidPassword = errors.New("Wrong email or password")

// IsHashed says whether a stored password is already a bcrypt hash. scribe and cliq (which share
// the person table) still store plain text, so anything else is treated as that.
func IsHashed(password string) bool {
	_, err := bcrypt.Cost([]byte(password))
	return err == nil
}

// HashPassword bcrypts a plain text password, leaving one that's already hashed (or empty) alone,
// so saving a person loaded with their hash doesn't hash it twice
func HashPassword(password string) (string, error) {
	if password == "" || IsHashed(password) {
		return password, nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

// comparePassword compares an attempt with the stored password. upgrade is true when the stored one
// was plain text, so the caller can swap it for a hash now that we know the password.
func comparePassword(stored string, attempt string) (ok bool, upgrade bool) {
	if stored == "" || attempt == "" {
		return false, false
	}
	if IsHashed(stored) {
		return bcrypt.CompareHashAndPassword([]byte(stored), []byte(attempt)) == nil, false
	}
	ok = subtle.ConstantTimeCompare([]byte(stored), []byte(attempt)) == 1
	return ok, ok
}

// passwordMatch is a person row the password worked for
type passwordMatch struct {
	PersonUlid string `db:"person_ulid"`
	SiteUlid   string `db:"site_ulid"`
	Password   string `db:"password"`
}

// checkPassword finds the people (one per site) with this email whose password matches,
// upgrading any plain text password it matched to a bcrypt hash
func checkPassword(ctx context.Context, store *datastore.Datastore, email string, password string) ([]*passwordMatch, error) {
	email = strings.TrimSpace(email)
	if email == "" || password == "" {
		return nil, ErrInvalidPassword
	}
	people := make([]*passwordMatch, 0)
	err := store.Select(ctx, &people, `
		select person_ulid, site_ulid, coalesce(password, '') as password from person
		where lower(email) = lower($1) and coalesce(password, '') <> ''
	`, email)
	if err != nil {
		return nil, err
	}

	matches := make([]*passwordMatch, 0, len(people))
	for _, p := range people {
		ok, upgrade := comparePassword(p.Password, password)
		if !ok {
			continue
		}
		matches = append(matches, p)
		if upgrade {
			upgradePassword(ctx, store, p.PersonUlid, password)
		}
	}
	if len(matches) == 0 {
		return nil, ErrInvalidPassword
	}
	return matches, nil
}

// upgradePassword is best effort: a failure just means it's tried again next login
func upgradePassword(ctx context.Context, store *datastore.Datastore, personUlid string, password string) {
	hash, err := HashPassword(password)
	if err != nil {
		slog.Error("access: couldn't hash password", "error", err)
		return
	}
	if _, err := store.Exec(ctx, "update person set password = $1 where person_ulid = $2", hash, personUlid); err != nil {
		slog.Error("access: couldn't upgrade password", "error", err, "person", personUlid)
	}
}
