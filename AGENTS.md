# Odyssey

One stop to manage your life and work. `docs/design.md` holds what has been decided, `docs/features.md` the named features, and `docs/open-questions.md` what is undecided.

## Rules

1. **Decisions:** `docs/design.md` records only what the owner has said. Do not add assumptions, recommendations or estimates to it.
2. **Style:** see [docs/style-guide.md](docs/style-guide.md), and [docs/ui-style-guide.md](docs/ui-style-guide.md) for anything visible.
3. **Tasks:** run `task` to list them. Hooks and CI call the tasks (`setup`, `fmt`, `check`, `test`, `scan`), never the raw tools.
4. **Dev env:** a Nix flake. Enter it with `nix develop`, or direnv with `.envrc`.
