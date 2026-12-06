package access

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"strings"
	"time"

	"github.com/nerdynz/datastore"
)

const (
	CodeTTL         = 10 * time.Minute
	CodeMaxAttempts = 5
)

var (
	ErrInvalidCode     = errors.New("Invalid or expired code")
	ErrTooManyAttempts = errors.New("Too many attempts, request a new code")
)

// loginCode is what we keep in the cache against the email while it waits to be used
type loginCode struct {
	Code     string    `json:"code"`
	Attempts int       `json:"attempts"`
	Expires  time.Time `json:"expires"`
}

func normaliseEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func codeKey(email string) string {
	return "login_code:" + normaliseEmail(email)
}

// RequestCode emails a 6 digit code to the user, valid for 10 minutes.
// A new request replaces any earlier code.
func RequestCode(ctx context.Context, store *datastore.Datastore, email string) error {
	email = strings.TrimSpace(email)
	if email == "" {
		return errors.New("No email provided")
	}

	// unknown emails get the same answer as known ones, there just isn't an email
	var exists bool
	var name string
	err := store.QueryRow(ctx, "select count(*) > 0, coalesce(max(name), '') from person where lower(email) = lower($1)", email).Scan(&exists, &name)
	if err != nil {
		return err
	}
	if !exists {
		slog.Warn("RequestCode: no person for email", "email", email)
		return nil
	}

	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return err
	}
	lc := &loginCode{
		Code:    fmt.Sprintf("%06d", n.Int64()),
		Expires: time.Now().Add(CodeTTL),
	}
	if err := saveCode(ctx, store, email, lc); err != nil {
		return err
	}

	if err := sendLoginCode(store, name, email, lc.Code); err != nil {
		slog.Error("RequestCode: failed to send", "error", err, "email", email)
		return fmt.Errorf("Couldn't send the login code: %w", err)
	}
	return nil
}

// UseCode checks the code against the one we sent, burning it on success or
// after too many wrong guesses
func UseCode(ctx context.Context, store *datastore.Datastore, email string, code string) error {
	code = strings.TrimSpace(code)
	if strings.TrimSpace(email) == "" || code == "" {
		return ErrInvalidCode
	}
	key := codeKey(email)
	blob, err := store.Cache.GetBytes(ctx, key)
	if err != nil {
		return ErrInvalidCode
	}
	lc := &loginCode{}
	if err := json.Unmarshal(blob, lc); err != nil || time.Now().After(lc.Expires) {
		return ErrInvalidCode
	}

	if subtle.ConstantTimeCompare([]byte(lc.Code), []byte(code)) == 1 {
		store.Cache.Del(ctx, key)
		return nil
	}

	lc.Attempts++
	if lc.Attempts >= CodeMaxAttempts {
		store.Cache.Del(ctx, key)
		return ErrTooManyAttempts
	}
	if err := saveCode(ctx, store, email, lc); err != nil {
		slog.Error("UseCode: failed to save attempts", "error", err)
	}
	return ErrInvalidCode
}

// saveCode keeps the original expiry so wrong guesses don't extend the code's life
func saveCode(ctx context.Context, store *datastore.Datastore, email string, lc *loginCode) error {
	ttl := time.Until(lc.Expires)
	if ttl < time.Second {
		return nil
	}
	blob, err := json.Marshal(lc)
	if err != nil {
		return err
	}
	return store.Cache.SetBytes(ctx, codeKey(email), blob, ttl)
}

func personUlid(ctx context.Context, store *datastore.Datastore, email string, siteUlid string) (string, error) {
	var ulid string
	err := store.QueryRow(ctx, "select person_ulid from person where lower(email) = lower($1) and site_ulid = $2 limit 1", strings.TrimSpace(email), siteUlid).Scan(&ulid)
	return ulid, err
}
