# Releasing

The Apps workflow (`.github/workflows/apps.yml`) builds the installers.

## 1. What is built

| Platform    | Installers                             | Where                     |
| ----------- | -------------------------------------- | ------------------------- |
| Android     | one APK for every phone architecture   | `odyssey-android`         |
| Linux x64   | `.deb`, `.rpm`                         | `odyssey-linux-x64`       |
| Linux arm64 | `.deb`, `.rpm`                         | `odyssey-linux-arm64`     |
| macOS       | one `.dmg` for Apple silicon and Intel | `odyssey-macos-universal` |
| Windows x64 | an NSIS `.exe`                         | `odyssey-windows-x64`     |

1. **Pull requests:** the apps are built to prove they compile. Nothing is uploaded.
2. **Pushes to main:** the installers are uploaded as run artifacts, kept for 14 days, and also replace the files of the `latest` pre-release. That release is deleted and made again on each push, so it always holds the newest build of main and its notes name the commit. It is a pre-release, so it is never the "Latest" release of the repository.
3. **Releases:** the installers and a `SHA256SUMS` file are attached to the GitHub release.
4. **iOS:** it is built for the simulator only. An iPhone installs only apps signed by an Apple developer account, so there is no installer yet. To run it on your own iPhone, build and install it by hand (section 4).
5. **Windows on Arm:** not built yet.

## 2. Setup once

1. **API address:** set the repository variable `API_URL` (Settings, Secrets and variables, Actions, Variables) to the address of the Odyssey API. A release build fails without it. A build of main without it still produces installers, but the app stops at start with a message that names the setting.
2. **Android signing (optional):** without it the APK is a debug build, which Android still installs, but it cannot be updated by a differently signed build. To sign a release build, add these repository secrets: `ANDROID_KEYSTORE_BASE64` (the keystore file, base64 encoded), `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS` and `ANDROID_KEY_PASSWORD`.
3. **Desktop signing:** the Windows and macOS installers are unsigned. Windows SmartScreen and macOS Gatekeeper warn when they are opened.

## 3. Making a release

1. Set `version` in `frontend/src-tauri/tauri.conf.json`, `frontend/src-tauri/Cargo.toml` and `frontend/package.json` to the new version, and commit.
2. Publish a GitHub release whose tag is `v` and that version, such as `v0.1.0`. The build fails if the tag and `tauri.conf.json` disagree.
3. When the workflow finishes, the installers are on the release page.

## 4. Test on iOS

This installs a standalone app on an iPhone. It runs without the Mac and talks to the hosted API. Do it on a Mac, because only Xcode can sign for a device.

Before you start:

1. **Mac tools:** Xcode, Bun, and Rust through rustup with the iOS targets (`rustup target add aarch64-apple-ios`). Run `bun install` in `frontend` once.
2. **Signing:** the Apple Development certificate is in the login keychain, and the team is set in `frontend/src-tauri/gen/apple`. The first build asks Xcode to create the provisioning profile.
3. **iPhone:** Developer Mode is on (Settings, Privacy & Security), the phone is connected to the Mac by cable and unlocked, and you tapped Trust on the phone when it asked.

Steps:

1. **Unlock the keychain** if you build over SSH or from a script. Xcode cannot use the signing key from a locked keychain and fails with `errSecInternalComponent`. A terminal on the Mac's own desktop needs no unlock.

   ```sh
   security unlock-keychain ~/Library/Keychains/login.keychain-db
   ```

2. **Build the app** with the API address baked in. Use the value of the `API_URL` repository variable.

   ```sh
   cd frontend
   VITE_API_URL=<API_URL> bun run tauri ios build --export-method debugging
   ```

   The signed app is `frontend/src-tauri/gen/apple/build/arm64/Odyssey.ipa`.

3. **Install it** on the phone. `xcrun devicectl list devices` shows the device id.

   ```sh
   xcrun devicectl device install app --device <device-id> src-tauri/gen/apple/build/arm64/Odyssey.ipa
   ```

4. **Trust the developer** on the phone, the first time only: Settings, General, VPN & Device Management, your Apple Development profile, Trust.

5. **Open Odyssey** from the home screen. To start it from the Mac instead, run `xcrun devicectl device process launch --device <device-id> com.chetansinghsajwan.odyssey` with the phone unlocked.

Notes:

1. **Expiry:** an app signed with a free Apple account stops opening after 7 days. Build and install it again. A paid Apple Developer Program account removes the limit.
2. **Data:** the app uses the hosted database, so an account made against a local backend does not exist there. Sign up again.
3. **Dev build:** `bun run tauri ios dev` installs a build that loads the app from a dev server on the Mac. It stops working when the Mac is off or the phone leaves its network, so use the steps above for a standalone app.
4. **Signing error:** if the build ends with `errSecInternalComponent` after the unlock, allow the signing tools to use the key once: `security set-key-partition-list -S apple-tool:,apple:,codesign: -s ~/Library/Keychains/login.keychain-db`. It asks for the keychain password.
