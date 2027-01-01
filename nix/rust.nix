# The Rust toolchain, with the std library of every target the Tauri apps are built for. The nixpkgs Rust
# has only the host target. `android` says whether the Android targets are needed.
{
    pkgs,
    android,
}: let
    inherit (pkgs.stdenv.hostPlatform) isDarwin isLinux;
in
    pkgs.rust-bin.stable.latest.default.override {
        extensions = ["clippy" "rustfmt" "rust-src"];
        targets =
            pkgs.lib.optionals isLinux ["x86_64-pc-windows-msvc"]
            ++ pkgs.lib.optionals android [
                "aarch64-linux-android"
                "armv7-linux-androideabi"
                "i686-linux-android"
                "x86_64-linux-android"
            ]
            ++ pkgs.lib.optionals isDarwin [
                "aarch64-apple-darwin"
                "x86_64-apple-darwin"
                "aarch64-apple-ios"
                "aarch64-apple-ios-sim"
                # `tauri ios init` installs every iOS target, the Intel simulator too.
                "x86_64-apple-ios"
            ];
    }
