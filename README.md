# Odyssey

One stop to manage your life and work: tasks, time tracking and finance tracking.

## Layout

- `backend/`: the Go REST API, its OpenAPI spec (`api/openapi.yaml`) and the Postgres migrations.
- `frontend/`: the SvelteKit single-page app, and the Tauri shell for the desktop and mobile apps (`src-tauri/`).
- `mochi/`: Mochi, the UI library the app is built from: its components, themes, motion and global styles. It and `frontend/` are one Bun workspace, with `package.json` and `bun.lock` at the repo root.
- `docs/`: `style-guide.md` (code style), `ui-style-guide.md` (how the UI looks and behaves) and `releasing.md`.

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

The container images are built by Nix (`nix/backend.nix`, `nix/frontend.nix`), with no Dockerfile, so they use the same Go and bun as the dev shell. The backend image: `task build-image-backend` builds it to `.out/backend-image`, `task run-image-backend` runs it locally, and `task push-image-backend` pushes it to `IMAGE_REGISTRY`. Deploy the pushed image to Cloud Run with `gcloud run deploy --image`. After `go.mod` or `go.sum` change, update `vendorHash` in `nix/backend.nix`. The web app image works the same way (`build-image-frontend`, `run-image-frontend`, `push-image-frontend`), and `API_URL` must be set to bake in the API address. After `bun.lock` changes, update `nodeModulesHash` in `nix/frontend.nix`.

To host the web app on Cloud Run, set `IMAGE_REGISTRY` (an Artifact Registry path), `FRONTEND_IMAGE`, `API_URL` (the backend's Cloud Run address), `FRONTEND_SERVICE` and `GCP_REGION`, log in with `gcloud auth login` and `gcloud auth configure-docker`, then run `task deploy-frontend`. Add the web app's address to the backend's `CORS_ORIGINS`.

When CI passes on main, `.github/workflows/deploy.yml` runs: `task migrate-prod` (goose on Neon), then `task deploy-backend` and `task deploy-frontend`. It signs in to Google Cloud with Workload Identity Federation and runs in the `production` GitHub environment. Set these repository variables: `GCP_WORKLOAD_IDENTITY_PROVIDER`, `GCP_SERVICE_ACCOUNT`, `GCP_REGION`, `IMAGE_REGISTRY`, `BACKEND_IMAGE`, `BACKEND_SERVICE`, `FRONTEND_IMAGE`, `FRONTEND_SERVICE` and `API_URL`. Set the secret `NEON_DATABASE_URL` (the direct, non-pooled connection string). The service account needs `roles/run.admin`, `roles/artifactregistry.writer` and `roles/iam.serviceAccountUser` on the Cloud Run runtime account. The backend service keeps its own `DATABASE_URL` and other settings between deploys.

Run `task` to list every task. `task check`, `task test` and `task scan` are what CI runs.
