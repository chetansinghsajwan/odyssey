# Style guide

The source of truth for style in this repo. `hk.pkl` runs the tools below; `task fmt` formats and `task check` checks.

## 1. General

1. **Indent:** 4 spaces, 2 for YAML, tabs for Go. `.editorconfig` holds the rules.
2. **Line endings and encoding:** LF and UTF-8, with a final newline and no trailing whitespace.
3. **Spelling:** `typos` checks every file.
4. **Commits:** Conventional Commits, verified by `cog verify` in the commit-msg hook.
5. **Emojis:** none, in code, comments, commit messages or files.

## 2. Tools by language

Only the languages in the repo have steps in `hk.pkl`. The rest are added with their first code.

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

The Linux desktop build runs locally. The Windows, macOS, Android and iOS builds run in `.github/workflows/apps.yml`. Those jobs use the runner's own tools and Bun, not the Nix dev shell, because Nix does not run on Windows. The builds are unsigned.

## 7. Frontend design

The decisions are in `design.md` section 13. In code:

1. **Colors:** never write a color in a component or in `app.css` outside the token block. Use the tokens (`var(--bg)`, `var(--surface)`, `var(--text)`, `var(--text-muted)`, `var(--border)`, `var(--accent)`, `var(--accent-text)`, `var(--red)`, `var(--green)`, `var(--yellow)`, `var(--purple)`), and `var(--c1)` to `var(--c6)` for the six category colors. A category's `colorIndex` (1 to 6) picks which one, so it has the same color in every chart.
2. **Themes:** a theme is one entry in `frontend/src/lib/theme/themes.ts`. Add one there and it appears in Settings.
3. **Shape:** 8px radius (`var(--radius)`) for controls and cards, 12px (`var(--radius-large)`) for columns, panels and cards of a page. 1px borders and no shadows.
4. **Icons:** Lucide, imported one by one from `@lucide/svelte/icons/<name>` so only the icons used ship.
5. **Motion:** 120ms (`var(--motion)`) transitions on color and border only. `app.css` turns them off for users who ask for reduced motion.
