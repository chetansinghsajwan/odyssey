# Releasing

The Apps workflow (`.github/workflows/apps.yml`) builds the installers.

## 1. What is built

| Platform    | Installers                             | Where                     |
| ----------- | -------------------------------------- | ------------------------- |
| Android     | one APK for every phone architecture   | `odyssey-android`         |
| Linux x64   | `.deb`, `.rpm`, `.AppImage`            | `odyssey-linux-x64`       |
| Linux arm64 | `.deb`, `.rpm`, `.AppImage`            | `odyssey-linux-arm64`     |
| macOS       | one `.dmg` for Apple silicon and Intel | `odyssey-macos-universal` |
| Windows x64 | `.msi` and an NSIS `.exe`              | `odyssey-windows-x64`     |

1. **Pull requests:** the apps are built to prove they compile. Nothing is uploaded.
2. **Pushes to main:** the installers are uploaded as run artifacts, kept for 14 days, and also replace the files of the `latest` pre-release. That release is deleted and made again on each push, so it always holds the newest build of main and its notes name the commit. It is a pre-release, so it is never the "Latest" release of the repository.
3. **Releases:** the installers and a `SHA256SUMS` file are attached to the GitHub release.
4. **iOS:** it is built for the simulator only. An iPhone installs only apps signed by an Apple developer account, so there is no installer yet.
5. **Windows on Arm:** not built yet.

## 2. Setup once

1. **API address:** set the repository variable `API_URL` (Settings, Secrets and variables, Actions, Variables) to the address of the Odyssey API. A release build fails without it. A build of main without it still produces installers, but the app stops at start with a message that names the setting.
2. **Android signing (optional):** without it the APK is a debug build, which Android still installs, but it cannot be updated by a differently signed build. To sign a release build, add these repository secrets: `ANDROID_KEYSTORE_BASE64` (the keystore file, base64 encoded), `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS` and `ANDROID_KEY_PASSWORD`.
3. **Desktop signing:** the Windows and macOS installers are unsigned. Windows SmartScreen and macOS Gatekeeper warn when they are opened.

## 3. Making a release

1. Set `version` in `frontend/src-tauri/tauri.conf.json`, `frontend/src-tauri/Cargo.toml` and `frontend/package.json` to the new version, and commit.
2. Publish a GitHub release whose tag is `v` and that version, such as `v0.1.0`. The build fails if the tag and `tauri.conf.json` disagree.
3. When the workflow finishes, the installers are on the release page.
