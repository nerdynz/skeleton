# skeleton

## Build/run/test policy

Dev workflow is `task` (the `default` task) (see `Taskfile.yml`), which runs three watchers
side by side, each with its own clearly labeled output:

- `templ:watch` -> `templ generate -watch`, regenerating `_templ.go` files
  from `.templ` sources. Templ's own compile errors show up here directly.
- `air` -> rebuilds `./tmp/main` via `go build` and restarts the server on
  `:9095` whenever `.go` files (including the generated `_templ.go`) change.
- `sass:watch` -> compiles `assets/scss/app.scss` to `assets/css/app.css`
  with dart-sass (`sass` CLI). `app.scss` pulls in the vendored Pico source
  at `assets/scss/pico` (fetched from the `@picocss/pico` npm tarball, not
  npm/node itself) plus our own overrides. `assets/` is excluded from air's
  watch list, so compiled CSS never triggers a Go rebuild. The task passes
  `--silence-deprecation=if-function` because the vendored Pico source
  itself uses a legacy Sass `if()` call internally — that's upstream's
  deprecation warning to fix, not ours, so don't try to patch the vendored
  files to silence it.

Front-end assets are vendored, not CDN-loaded: `assets/js/htmx.min.js` was
fetched from the `htmx.org` npm tarball (pinned to `4.0.0`, the `next`
dist-tag — npm's `latest` is still `2.0.10`, but the app already targeted
htmx 4 before this was vendored, so that pin was kept deliberately) and
`assets/scss/pico` from `@picocss/pico`, both served locally via the
`/assets/` static route in `routes.go`. Don't reintroduce CDN `<script>`/
`<link>` tags for these.

`assets/js/satchel-image-upload.js` is vendored the same way: it's the
standalone `<image-upload>` web component built by `../satchel` (Vue bundled
in), copied over with `task satchel:vendor`. Don't edit it here — change
satchel's `src/web-components` / `ImageUpload.vue`, run `pnpm build` there,
then re-vendor.

## Image upload

The home page (`views/home.templ`) is the image uploader. `<image-upload>`
talks to the handlers in `images.go` (`POST /image`, `GET`/`DELETE
/image/:ulid`); originals land in `./static/` (served at `/static/`), and each
save starts the go-workflows job in `rpc/workflows` that writes
`_mobile`…`_fullhd` WebP crops beside the original. Jobs run on the
`skeleton` queue because the `scribe` database (and its workflow tables) is
shared with scribe, whose worker uses the default queue. Images are scoped to
the site in `SITE_ULID` (`.env`) via `siteMiddleware` in `main.go`.

Splitting these apart (rather than air running `templ generate && go build`
as a single chained command) exists specifically so templ errors are never
buried in air's build log — see `.air.toml`, whose `cmd` is just `go build`
now, and which no longer watches raw `.templ` files.

Because of this:

- **Never run `go build`, `go run`, `templ generate`, or `go test`** to
  verify a change. The watchers already do this on save.
- **Never start, stop, or kill the app/server process** (e.g. hunting for
  something bound to `:9095`) — assume `task` (the `default` task) is already running and
  treat it as out of bounds.
- If you need to confirm a change compiled, read `tmp/build-errors.log`
  (go build errors) or the `templ:watch` terminal output (templ errors)
  instead of invoking the compiler yourself.
- If you need to verify runtime behavior (e.g. curl an endpoint), it's fine
  to issue requests against the already-running server on `:9095`, but do
  not manage its lifecycle.

## Login

Passwordless email-code login, ported from cliq (`access/`, `views/login.templ`):

- `/login` asks for an email (and a site, if the email belongs to more than one), emails a
  6 digit code valid for 10 minutes (5 wrong guesses burns it), and `POST /login` swaps the
  code for a `security` session. The token rides in the `UserCookie` cookie (HttpOnly,
  SameSite=Lax, Secure in production).
- Wrap app handlers in `access.RequireLogin(...)` (not `mantra.SECURE`, which renders a 403
  instead of redirecting). It sends anonymous users to `/login?next=…` and puts the user on
  the context for `views.CurrentUser(ctx)`.
- Sessions and codes live in redis when `REDIS_URL` is set, otherwise in memory (lost
  whenever air restarts the server).
- Codes are emailed via `SMTP_FROM_ADDRESS` / `SMTP_PASSWORD` (optional `SMTP_FROM_NAME`,
  `SMTP_USERNAME`, `SMTP_HOST` defaulting to iCloud's `smtp.mail.me.com:587`). In
  development with those unset, the code is logged instead of emailed.
