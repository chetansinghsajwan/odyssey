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

1. **Colors:** never write a color in a component or in `app.css` outside the token block. Use the tokens (`var(--bg)`, `var(--surface)`, `var(--text)`, `var(--text-muted)`, `var(--border)`, `var(--accent)`, `var(--accent-text)`, `var(--now)`, `var(--red)`, `var(--green)`, `var(--yellow)`, `var(--purple)`), and `var(--c1)` to `var(--c6)` for the six category colors. The only exception is a provider logo, such as the Google mark in `ProviderIcon.svelte`, which keeps the colors its brand requires. A category's `colorIndex` (1 to 6) picks which one, so it has the same color in every chart.
2. **Themes:** a theme is one entry in `frontend/src/lib/theme/themes.ts`. Add one there and it appears in Settings.
3. **Shape:** 6px radius (`var(--radius)`) for controls and cards, 10px (`var(--radius-large)`) for panels and cards of a page. 1px borders and no shadows. Pills, dots and avatars are fully round (999px), and small marks such as checkboxes, swatches and bars use 4px or 5px. A selected-row bar is a pseudo-element, not an inset shadow, and a focus ring on a field is an `outline`.
4. **Icons:** Lucide, imported one by one from `@lucide/svelte/icons/<name>` so only the icons used ship.
5. **Motion:** subtle and fast. Controls change color and border over `var(--motion)` (120ms) and nothing else. Anything that moves answers an action and shows what changed: a dialog or panel opening or closing, a card moving to another column, a group collapsing, a checkbox being ticked, a progress bar filling. Decorative motion is not used: no entrance animation on page load or on every section, no hover effects on cards. Rules:
   - **Svelte transitions:** use `in:`, `out:` and `transition:` with the helpers in `src/lib/motion.ts` (`panel`, `dialog`, `backdrop`, `arrive`, `collapse`) and `animate:flip` with `ms(quick)`. Never import a transition from `svelte/transition` and give it a literal duration, because only `ms()` returns 0 for reduced motion.
   - **Durations:** `quick` (160ms) for dialogs, panels, collapsing and reordering. 200ms ease-out for widths of progress fills. 120ms for color and border.
   - **CSS motion:** keep it to `transition` and `animation` that the global `prefers-reduced-motion` block in `app.css` switches off.
   - **Dragging:** a dragged item follows the pointer with no easing. Only what happens after the drop animates.
6. **Type:** two variable fonts, imported once in `routes/+layout.svelte`. Literata (`@fontsource-variable/literata`) is the display face for page titles, group and day headings and the brand, as `var(--font-display)`. Source Sans 3 (`@fontsource-variable/source-sans-3`) is the body face for everything else, as `var(--font-body)` on `body`. Never name another font family in a component. To change a font, change its package, the import and the variable in `app.css`. Choose a face with a plain zero, because amounts are everywhere.
7. **Type scale:** font sizes come from `var(--text-2xs)` (12px), `--text-xs` (13px), `--text-sm` (14px), `--text-md` (16px), `--text-base` (18px), `--text-lg` (22px), `--text-xl` (30px) and `--text-2xl` (44px). Do not write a size in rem or px in a component. Labels and headings are in sentence case, never all caps.
8. **Route:** a sidebar link, a day of transactions and a group of tasks are stops on a route: a ring on a 1.5px line, drawn with a pseudo-element. A filled ring in `var(--now)` marks the present, and `var(--now)` is used for nothing else. Primary actions use `var(--accent)`, never `var(--now)`.
9. **Bulk selection:** a picked row has a 12% accent background, a picked board card an accent border and outline, and each row has a 1.25rem square checkbox (`.pick`) shown only for a coarse pointer. The bulk bar floats at the bottom of the content with a 1px border and no shadow. Selection state lives in `src/lib/selection`, one `Selection` for tasks and one for transactions.
