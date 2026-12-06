# skeleton

- `rpc/` - the Go server: Twirp services, the emailed-code login (`rpc/access`) and uploads (via `../media`).
- `spa/` - the Vue admin, including its login screen (`spa/src/access/Login.vue`).

## Dev dependencies

The dev workflow (see `Taskfile.yml`) shells out to a globally installed CLI
tool rather than vendoring it as a project dependency:

- [`air`](https://github.com/air-verse/air) - rebuilds and restarts the server on file change.
