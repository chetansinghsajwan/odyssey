#!/usr/bin/env bash
# Temporary: prints where the macOS shell finds the Apple and Rust tools.
command -v -a rustup xcode-select xcrun || true
xcode-select -p
echo "DEVELOPER_DIR=${DEVELOPER_DIR:-} SDKROOT=${SDKROOT:-}"
ls "$(xcode-select -p)/Platforms" || true
rustup target list --installed || true
sysroot="$(rustc --print sysroot)"
echo "$sysroot"
ls "$sysroot/lib/rustlib"
echo "$PATH" | tr ':' '\n'
