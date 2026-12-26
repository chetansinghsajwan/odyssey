# Style guide

The source of truth for style in this repo. `.config/hk.pkl` runs the tools below; `task fmt` formats and `task check` checks.

## 1. General

1. **Indent:** 4 spaces, 2 for YAML, tabs for Go. `.editorconfig` holds the rules.
2. **Line endings and encoding:** LF and UTF-8, with a final newline and no trailing whitespace.
3. **Spelling:** `typos` checks every file.
4. **Commits:** Conventional Commits, verified by `cog verify` in the commit-msg hook.
5. **Emojis:** none, in code, comments, commit messages or files.

## 2. Tools by language

Only the languages in the repo have steps in `.config/hk.pkl`. The rest are added with their first code.

| Language           | Format               | Lint                | Status                 |
| ------------------ | -------------------- | ------------------- | ---------------------- |
| GitHub Actions     | none                 | actionlint, zizmor  | in use                 |
| JSON               | Biome                | Biome               | in use                 |
| Markdown           | rumdl, then dprint   | rumdl               | in use                 |
| Nix                | alejandra (4 spaces) | statix, deadnix     | in use                 |
| TOML               | taplo                | taplo               | in use                 |
| YAML               | yamlfmt              | none exists         | in use                 |
| Go                 | gofumpt              | golangci-lint       | in use                 |
| Rust (Tauri shell) | rustfmt              | clippy              | in use                 |
| SQL                | sqruff               | sqruff              | in use                 |
| TypeScript, Svelte | Biome (TypeScript)   | Biome, svelte-check | in use, see note below |

Svelte files have no formatter yet, because Biome does not format them fully. Write them with 4 spaces and double quotes to match the TypeScript files.

SQL keywords, data types and literals are in capital letters (`CREATE TABLE`, `UUID`, `NOT NULL`). Function names and identifiers stay lowercase. sqruff enforces this outside `$$` bodies, so write the keywords inside a function body in capitals by hand. Our own enum types count as data types, so sqruff writes them in capitals where a column or `DROP TYPE` uses them (`SIGN_IN_PROVIDER`) and leaves the `CREATE TYPE` name lowercase. Postgres reads both the same.

## 3. Tests

1. **Backend:** `go test`, run by `task test-backend`.
2. **Frontend:** Vitest, run by `task test-frontend`.
3. **Rust:** cargo-nextest, run by `task test-tauri`.

## 4. Scanners

`task scan` runs gitleaks for secrets, osv-scanner and cargo-deny for dependencies, semgrep for SAST and trivy for IaC and containers.

## 5. Generated code

`task generate` writes `backend/internal/api/api.gen.go` and `frontend/src/lib/api/schema.d.ts` from `backend/api/openapi.yaml`. Do not edit them by hand. CI fails when they are out of date.

## 6. App builds

Every app build runs in the Nix dev shell, locally and in `.github/workflows/apps.yml`, through the `build-desktop`, `build-android` and `build-ios` tasks. The Windows installer is cross-compiled on Linux, and the macOS and iOS builds use the Xcode of the machine. The release publish jobs use the runner's own `gh`, since they only upload files. The builds are unsigned.

## 7. Frontend design

The decisions are in `design.md` section 13, and the rules for colors, type, shape, buttons, checkboxes, motion and layout are in [ui-style-guide.md](ui-style-guide.md).
