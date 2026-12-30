# Odyssey

One stop to manage your life and work.

## Rules

1. **Style:** see [docs/style-guide.md](docs/style-guide.md), and [docs/ui-style-guide.md](docs/ui-style-guide.md) for anything visible.
2. **Tasks:** run `task` to list them. Hooks and CI call the tasks (`setup`, `fmt`, `check`, `test`, `scan`), never the raw tools.
3. **Dev env:** a Nix flake. Enter it with `nix develop`, or direnv with `.envrc`.
