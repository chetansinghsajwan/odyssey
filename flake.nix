{
    description = "Odyssey: one stop to manage your life and work";

    inputs = {
        nixpkgs.url = "github:nixos/nixpkgs/nixos-unstable";

        # semgrep-core fails to build on the current unstable (a patchelf assertion), so semgrep comes
        # from this older revision. Drop it when unstable builds semgrep again.
        nixpkgs-semgrep.url = "github:nixos/nixpkgs/d5cc6833999746cffdfe0598f7bc801a57b887a9";

        # Rust with the cross-compile targets of the Tauri apps (Windows, Android, iOS, macOS). The
        # nixpkgs Rust has only the host target.
        rust-overlay = {
            url = "github:oxalica/rust-overlay";
            inputs.nixpkgs.follows = "nixpkgs";
        };
    };

    outputs = {
        nixpkgs,
        nixpkgs-semgrep,
        rust-overlay,
        ...
    }: let
        systems = ["x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin"];
        # The Android SDK is unfree and its licence must be accepted to install it.
        forEachSystem = f:
            nixpkgs.lib.genAttrs systems (sys:
                f sys (import nixpkgs {
                    system = sys;
                    overlays = [rust-overlay.overlays.default];
                    config = {
                        allowUnfree = true;
                        android_sdk.accept_license = true;
                    };
                }));
    in {
        packages = forEachSystem (
            sys: pkgs: let
                backend = import ./nix/backend.nix {inherit pkgs;};
                # The web app bakes in the API address, read from API_URL. Reading it needs --impure; without
                # it the address is empty and building the web app fails with a message.
                frontend = import ./nix/frontend.nix {
                    inherit pkgs;
                    system = sys;
                    apiUrl = builtins.getEnv "API_URL";
                };
            in
                {
                    backend = backend.package;
                    frontend = frontend.package;
                }
                # The images are for Linux hosts, such as Cloud Run, so they are built only on Linux.
                // pkgs.lib.optionalAttrs pkgs.stdenv.hostPlatform.isLinux {
                    backend-image = backend.image;
                    frontend-image = frontend.image;
                }
        );

        devShells = forEachSystem (
            sys: pkgs: let
                inherit (pkgs.stdenv.hostPlatform) isDarwin isLinux;
                android = import ./nix/android.nix {
                    inherit pkgs;
                    system = sys;
                };
                rust = import ./nix/rust.nix {
                    inherit pkgs;
                    android = android.supported;
                };
            in {
                default = pkgs.mkShell (android.env
                    // {
                        # The prebuilt Tauri CLI from npm links against liblzma, which Nix does not put on
                        # the default library path.
                        LD_LIBRARY_PATH = pkgs.lib.makeLibraryPath [pkgs.xz];

                        # The libraries Tauri links against on Linux.
                        buildInputs = pkgs.lib.optionals pkgs.stdenv.hostPlatform.isLinux (with pkgs; [
                            webkitgtk_4_1
                            libayatana-appindicator
                            xdotool
                            gtk3
                            libsoup_3
                            librsvg
                            openssl
                        ]);

                        packages = with pkgs;
                            [
                                # Task runner, git hooks and commit linting.
                                go-task
                                hk
                                cocogitto

                                # Backend (Go, Postgres migrations) and frontend (SvelteKit, TypeScript).
                                go
                                gofumpt
                                golangci-lint
                                goose
                                oapi-codegen
                                postgresql
                                bun
                                jq

                                # Google Cloud CLI, to deploy the backend to Cloud Run.
                                google-cloud-sdk

                                # Docker client, to run the backend image locally (it needs a Docker daemon), and
                                # skopeo, to load and push the image that Nix builds.
                                docker
                                skopeo

                                # Tauri shell (frontend/src-tauri), with the cross-compile targets from the Rust
                                # toolchain above.
                                rust
                                # The Tauri CLI asks rustup, when it is on PATH, which targets are installed, and
                                # rustup knows nothing of the Nix toolchain. This rustup comes first on PATH and
                                # always fails, so the CLI trusts the Nix toolchain, and the host's rustup (CI
                                # runners have one) is never used.
                                (writeShellScriptBin "rustup" ''
                                    echo "rustup is not used in this shell: the Nix toolchain in nix/rust.nix has every target." >&2
                                    exit 1
                                '')
                                cargo-nextest
                                cargo-deny
                                pkg-config

                                # Formatters and linters. A language's tools are added with its first code.
                                alejandra
                                sqruff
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
                            ]
                            # The Windows installer is cross-compiled on Linux: cargo-xwin fetches the Windows SDK,
                            # and Tauri builds the NSIS installer with makensis.
                            ++ pkgs.lib.optionals isLinux (with pkgs; [
                                cargo-xwin
                                patchelf
                                file
                                nsis
                                llvmPackages.clang-unwrapped
                                llvmPackages.lld
                                # llvm-rc, which compiles the Windows resources (icon, version) of the app.
                                llvmPackages.llvm
                            ])
                            # The Neon CLI (neon), for the cloud Postgres and its object storage. Upstream has no
                            # Linux arm64 build.
                            ++ pkgs.lib.optional (sys != "aarch64-linux") (import ./nix/neon.nix {
                                inherit pkgs;
                                system = sys;
                            })
                            ++ android.packages
                            # Xcode itself cannot come from Nix. The macOS and iOS builds use the Xcode of the
                            # machine, and Nix supplies the rest.
                            ++ pkgs.lib.optionals isDarwin [pkgs.xcodegen];

                        # Settings the tasks read. Set any of them before entering the shell to override it.
                        # The registry defaults to ghcr.io under the owner of the origin remote, so no owner
                        # is written in this repo.
                        shellHook = ''
                            ${pkgs.lib.optionalString isDarwin ''
                                # Use the Xcode of the machine, not the macOS SDK that Nix points at. Only Xcode has
                                # the iOS SDKs.
                                unset SDKROOT
                                # xcode-select prints DEVELOPER_DIR when it is set, and the Nix SDK sets it.
                                export DEVELOPER_DIR="$(env -u DEVELOPER_DIR /usr/bin/xcode-select -p)"
                                # The iOS targets compile and link with the clang of Xcode. The Nix clang wrapper
                                # adds macOS-only flags, which clang rejects for iOS.
                                for triple in aarch64_apple_ios aarch64_apple_ios_sim x86_64_apple_ios; do
                                    export "CC_$triple=/usr/bin/clang" "CXX_$triple=/usr/bin/clang++" "AR_$triple=/usr/bin/ar"
                                    export "CARGO_TARGET_$(printf %s "$triple" | tr a-z A-Z)_LINKER=/usr/bin/clang"
                                done
                            ''}
                            export BACKEND_PORT="''${BACKEND_PORT:-8080}"
                            export BACKEND_IMAGE="''${BACKEND_IMAGE:-odyssey-backend}"
                            export FRONTEND_PORT="''${FRONTEND_PORT:-8081}"
                            export FRONTEND_IMAGE="''${FRONTEND_IMAGE:-odyssey-frontend}"
                            if [ -z "''${IMAGE_REGISTRY:-}" ]; then
                                owner=$(git remote get-url origin 2>/dev/null | sed -E 's#^.*github\.com[:/]##; s#/.*##' | tr A-Z a-z)
                                if [ -n "$owner" ]; then
                                    export IMAGE_REGISTRY="ghcr.io/$owner"
                                fi
                            fi
                        '';
                    });
            }
        );
    };
}
