# skeleton

## Build/run/test policy

Dev workflow is `task` (the `default` task) (see `Taskfile.yml`), which runs three tasks in
parallel, each line prefixed with its task name:

- `go`: `air` in `rpc/` under `dotenvx run`. It rebuilds `rpc/tmp/main` via `go build` and
  restarts the server on `:9095` whenever `.go` files change (see `rpc/.air.toml`).
- `fe`: the spa's vite dev server (`pnpm dev` in `spa/`, under the node version in `.nvmrc`).
- `sass`: recompiles `spa/src/main.scss` to `spa/src/assets/main.css` on change.

Each one stops its own leftovers first, so re-running `task` replaces the previous run.
`task run-debug` is the same with the server under headless Delve on `:2345`
(`rpc/.air.debug.toml`), `task stop` stops everything, and `task tmux` runs each in a pane.

The front end is the Vue spa in `spa/`. There's no server-rendered HTML any
more (templ, htmx, Pico and the `assets/` folder are gone), so don't
reintroduce them.

Because of this:

- **Never run `go build`, `go run`, or `go test`** to verify a change. The
  watcher already does this on save.
- **Never start, stop, or kill the app/server process** (e.g. hunting for
  something bound to `:9095`, or running `task`, `task stop` or any `stop-*` task) — assume
  `task` (the `default` task) is already running and treat it as out of bounds.
- If you need to confirm a change compiled, read `rpc/tmp/build-errors.log`
  (go build errors) instead of invoking the compiler yourself.
- If you need to verify runtime behavior (e.g. curl an endpoint), it's fine
  to issue requests against the already-running server on `:9095`, but do
  not manage its lifecycle.

## Env

Settings live in `rpc/.env`, encrypted with dotenvx; `task` runs air under
`dotenvx run -f .env`, which decrypts them into the server's environment. The private key is
`rpc/.env.keys`. Both are gitignored, and the key must never be committed. To change a value,
`task decrypt`, edit, then `task encrypt` (or `dotenvx set KEY value -f rpc/.env`, which
encrypts as it goes). PP reads `rpc/.env` too (via dotenvx-go), so its `DATABASE_URL` is
the one place the database is configured.

Errors go to Tindra (Sentry protocol): `SENTRY_DSN` in `rpc/.env` for the server (`rpc/sentry.go`,
which also reports panics), and `VITE_SENTRY_DSN` at spa build time (`spa/src/main.ts`). Unset, nothing
is sent. See pocketprotector's `setup.md`.

## Database

A project scaffolded from skeleton gets its own, empty database. `migrations/1793497000_baseline`
creates what skeleton started from (`site`, `person` and the `ulid()` function), dated before every
other migration so a database that already has them (skeleton's own, shared with scribe) never runs it.

## Uploads

Image and file uploads are the shared `github.com/nerdynz/media` module (`../media`, pulled in
with a `replace` in `rpc/go.mod` since it isn't published); `../media/docs/uploads.md` is the
contract. Don't write upload handlers here — add what's missing to media.

- `main.go` builds the service and `routes.go` mounts it: `/image`, `/images`, `/file`, `/files`,
  with images served publicly from `/uploads/images` (on disk at `./uploads/images`, files at
  `./uploads/files`).
- Uploads are scoped to the logged in user's site (`sessionSite` in `main.go`).
- Image processing runs as media's go-workflows job on the `skeleton` queue, because the database
  (and its workflow tables) is shared with scribe.
- The `image` and `file` tables come from `migrations/`, copied from `../media/migrations`. The
  image down migration is a no-op so a rollback can't drop scribe's shared table.
- The spa uses satchel's `ImageUpload` / `FileUpload` (see `spa/src/uploads/Uploads.vue`).

## Sites

There's no fixed site: everything is scoped to the logged in user's site. Mount twirp servers
with `r.Twirp(server, mantra.SECURE)` (see `routes.go`); mantra then checks the session and puts
its site on the context as `"site_ulid"`, which the generated rpc helpers scope their queries to.
Don't mount rpc servers `OPEN` or `TODO`, since nothing sets `"site_ulid"` for them.

## Login

Email and password login, with an emailed code as the alternative (`rpc/access/`,
`spa/src/access/Login.vue`):

- The spa's `/login` route shows email and password first and posts them to
  `POST /session/password`. If the password works for the email on more than one site it answers
  with those sites, the spa asks which, and posts again with `siteUlid`.
- Passwords are bcrypt hashed (`rpc/access/password.go`). The person table is shared with scribe
  and cliq, which still store plain text, so a plain text password is accepted once and swapped
  for its hash on that login (after which scribe's and cliq's plain text check no longer works
  for that person). `person.beforeSave` hashes any plain text password it's given.
- "Email me a code instead" switches to the code flow, ported from cliq: it asks for an email (and
  a site, if the email belongs to more than one) and posts it to `POST /session/code`, which
  emails a 6 digit code valid for 10 minutes (5 wrong guesses burns it). `POST /session` swaps the code for a `security` session; the token rides in
  the `UserCookie` cookie (HttpOnly, SameSite=Lax, Secure in production). `GET /session` returns
  the logged in user and their sites (401 when nobody is), and `POST /logout` ends it.
- The spa router sends anyone without a session to `/login?next=…`; routes with `meta.isPublic`
  are exempt.
- Wrap plain HTTP handlers in `access.RequireLogin(...)`. It answers anonymous requests with a 401
  JSON error and puts the `*security.SessionUser` on the context under `"User"`.
- Sessions and codes live in redis when `REDIS_URL` is set, otherwise in memory (lost
  whenever air restarts the server).
- Codes are emailed via `SMTP_FROM_ADDRESS` / `SMTP_PASSWORD` (optional `SMTP_FROM_NAME`,
  `SMTP_USERNAME`, `SMTP_HOST` defaulting to iCloud's `smtp.mail.me.com:587`). In
  development with those unset, the code is logged instead of emailed.
