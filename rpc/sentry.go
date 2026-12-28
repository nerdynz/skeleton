package main

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/getsentry/sentry-go"
	sentryhttp "github.com/getsentry/sentry-go/http"
	"github.com/nerdynz/trove"
)

// initSentry reports errors and panics to Tindra, which takes the Sentry protocol. SENTRY_DSN
// is the project's DSN from Tindra (see pocketprotector's setup.md); unset, nothing is sent. call the returned
// func on the way out so queued events are delivered
func initSentry(settings *trove.Settings) func() {
	dsn := settings.Get("SENTRY_DSN")
	if dsn == "" {
		return func() {}
	}
	env := "production"
	if settings.IsDevelopment() {
		env = "development"
	}
	err := sentry.Init(sentry.ClientOptions{
		Dsn:         dsn,
		Environment: env,
		Release:     settings.Get("SENTRY_RELEASE"),
	})
	if err != nil {
		slog.Error("sentry unavailable", "err", err)
		return func() {}
	}
	return func() { sentry.Flush(2 * time.Second) }
}

// withSentry reports panics in h. it re-panics so mantra's recovery still answers the request
func withSentry(h http.Handler) http.Handler {
	return sentryhttp.New(sentryhttp.Options{Repanic: true}).Handle(h)
}
