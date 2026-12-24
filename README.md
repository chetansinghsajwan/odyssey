# Odyssey

One stop to manage your life and work: tasks, time tracking and finance tracking.

## Layout

- `backend/`: the Go REST API, its OpenAPI spec (`api/openapi.yaml`) and the Postgres migrations.
- `frontend/`: the SvelteKit single-page app, and the Tauri shell for the desktop and mobile apps (`src-tauri/`).
- `docs/`: `design.md` (what has been decided), `features.md` (the features named), `open-questions.md` (what is undecided) and `style-guide.md`.

## Run it locally

Enter the dev shell with `nix develop` (or direnv), then:

```sh
task setup           # install the git hooks and the dependencies
task migrate         # create the tables in the local Postgres (starts it if needed)
task start-backend   # the API on port 8080
task start-frontend  # the app on port 5173, which forwards /api to the backend
```

The backend reads `PORT`, `DATABASE_URL` and `RECEIPTS_DIR`, and these optional settings:

- `CORS_ORIGINS`: comma-separated origins of web pages that may call the API, added to the Tauri app origins that are always allowed. No wildcard.
- `POOL_MAX_CONNS`: the most database connections, default twice the CPU count and at least 10.
- `LOG_LEVEL`: `debug`, `info`, `warn` or `error`, default `info`. `debug` adds one entry per request. Without it, only 4xx and 5xx requests are logged.
- `LOG_FORMAT`: `json` (default, for Cloud Logging) or `text` (for a terminal).
- `TRUSTED_PROXY`: `true` when a proxy sets `X-Forwarded-For`, so sign-in rate limits use the client address from it. Leave it unset otherwise, because a client can fake the header.

Receipts go to the disk in `RECEIPTS_DIR` unless `RECEIPTS_BUCKET` is set, which sends them to an S3-compatible bucket such as Neon object storage. It needs `AWS_ENDPOINT_URL_S3`, `AWS_REGION`, `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY`, which `neon env pull` writes, and the bucket must exist. In production use the bucket, or make `RECEIPTS_DIR` a persistent volume.

Run `task` to list every task. `task check`, `task test` and `task scan` are what CI runs.
