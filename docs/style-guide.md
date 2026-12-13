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

| Language           | Format               | Lint                | Status                   |
| ------------------ | -------------------- | ------------------- | ------------------------ |
| JSON               | Biome                | Biome               | in use                   |
| Markdown           | rumdl, then dprint   | rumdl               | in use                   |
| Nix                | alejandra (4 spaces) | statix, deadnix     | in use                   |
| TOML               | taplo                | taplo               | in use                   |
| YAML               | yamlfmt              | none exists         | in use                   |
| Go                 | gofumpt              | golangci-lint       | with the backend         |
| Rust (Tauri shell) | rustfmt              | clippy              | with the Tauri shell     |
| SQL                | sqruff               | sqruff              | with the first migration |
| TypeScript, Svelte | Biome                | Biome, svelte-check | with the frontend        |

## 3. Tests

1. **Backend:** `go test`, once there is backend code.
2. **Frontend:** Vitest.
3. **Rust:** cargo-nextest.

## 4. Scanners

`task scan` runs gitleaks for secrets, semgrep for SAST and trivy for IaC and containers. osv-scanner for dependencies is added with the first lockfile.
