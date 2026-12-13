{
    description = "Odyssey: one stop to manage your life and work";

    inputs = {
        nixpkgs.url = "github:nixos/nixpkgs/nixos-unstable";

        # semgrep-core fails to build on the current unstable (a patchelf assertion), so semgrep comes
        # from this older revision. Drop it when unstable builds semgrep again.
        nixpkgs-semgrep.url = "github:nixos/nixpkgs/d5cc6833999746cffdfe0598f7bc801a57b887a9";
    };

    outputs = {
        nixpkgs,
        nixpkgs-semgrep,
        ...
    }: let
        systems = ["x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin"];
        forEachSystem = f: nixpkgs.lib.genAttrs systems (sys: f sys nixpkgs.legacyPackages.${sys});
    in {
        devShells = forEachSystem (
            sys: pkgs: {
                default = pkgs.mkShell {
                    packages = with pkgs; [
                        # Task runner, git hooks and commit linting.
                        go-task
                        hk
                        cocogitto

                        # Backend (Go, Postgres migrations) and frontend (SvelteKit, TypeScript).
                        go
                        gofumpt
                        golangci-lint
                        goose
                        sqruff
                        bun
                        nodejs

                        # Formatters and linters. A language's tools are added with its first code.
                        alejandra
                        statix
                        deadnix
                        biome
                        taplo
                        dprint
                        rumdl
                        yamlfmt
                        typos
                        actionlint
                        zizmor

                        # Vulnerability scanners.
                        osv-scanner
                        gitleaks
                        trivy
                        nixpkgs-semgrep.legacyPackages.${sys}.semgrep
                    ];
                };
            }
        );
    };
}
