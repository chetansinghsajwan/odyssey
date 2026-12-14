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
task dev-backend     # the API on port 8080
task dev-frontend    # the app on port 5173, which forwards /api to the backend
```

Run `task` to list every task. `task check`, `task test` and `task scan` are what CI runs.
