# ConfigMagic for Android and iOS

A thin native shell around the phone-friendly pages a ConfigMagic server already serves (project sign-in, wiki, tickets, the administration site). It does **not** run Fossil on the phone and has no local projects.

```
mobile/
  chooser.template.html   the server chooser page (source)
  build-chooser.py        inlines branding/icon.svg -> shared/chooser.html
  shared/chooser.html     used by both apps (bundled as an asset / resource)
  android/                Kotlin + WebView, Gradle
  ios/                    SwiftUI + WKWebView, described for XcodeGen (project.yml)
```

## How it behaves (both apps)

- Opens the bundled **chooser**: a list of servers kept on the phone (name and `https://` address). Tap one to open it; the last one used opens automatically next time. Menu **Servers** goes back to the list.
- Only `https` pages load in the app, sign-in redirects included. A server address with a user name or password, plain `http`, or any other scheme is refused. `mailto:` and `tel:` go to the system; downloads open in the browser.
- If a server cannot be reached the chooser comes back with the address in an error message.
- Cookies are kept, so the single sign-on session survives restarts (as far as the server's own session lasts).

After editing `chooser.template.html` or `branding/icon.svg`, run `python3 mobile/build-chooser.py` from the repository root.

## The Android home screen

On Android the chooser page is also a home screen: the person's projects on the server, their Fossil pages and history, access and administration links, settings and `configmagic://` links. The page asks `/api/projects`, `/api/feed` and `/api/update` on the app's own address; `ServerApi.kt` answers them natively, read only, over https, with the cookies of the sign-in. iOS shows the plain chooser.

## Android

```bash
export ANDROID_HOME=/path/to/android-sdk      # platform 34 and build-tools 34.0.0
cd mobile/android
gradle assembleRelease -PversionName=0.1.9 -PversionCode=1
# app/build/outputs/apk/release/app-release.apk
```

Gradle 8.14 and JDK 17 or newer. The release build is signed with the **debug key** (so it installs by hand); for the Play Store add your own signing config. The release workflow builds it on every tag as `ConfigMagic-android.apk`.

## iOS

```bash
brew install xcodegen
cd mobile/ios && xcodegen generate && open ConfigMagic.xcodeproj
```

Run on a simulator, or sign with your own team to install on a device. The release workflow builds an **unsigned** `ConfigMagic-ios-unsigned.ipa` only when started by hand with "macos" ticked; it must be re-signed (for example with AltStore or Sideloadly) before a phone accepts it. iOS 16 or newer. The server list is kept in the app's settings, because a bundled page has no durable `localStorage` in `WKWebView`.

## What has been checked

- The chooser page: in a browser, all its rules (https only, no credentials, duplicates, escaping, automatic opening, error display, French and English, light and dark, the iOS storage hook).
- Android: builds with the Android SDK 34 (APK created, signed, manifest has `usesCleartextTraffic=false`, chooser and icons packaged).
- **Not checked:** running either app on a phone or emulator; the iOS app has never been compiled (no Xcode here), so its first CI run may need a small fix.

## The Android signing key

Android installs an app over an earlier one only when both are signed with the same key. The
releases take that key from two secrets of the repository. Make it once, **outside the
repository**, keep the file and its password somewhere safe (a lost key means everyone has to
uninstall once more), and give both to GitHub; `keytool` and `gh` ask for the password, so it is
not typed on a command line:

```bash
keytool -genkeypair -keystore ~/configmagic.keystore -alias configmagic -keyalg RSA -keysize 4096 -validity 10000
```

```bash
base64 -w0 ~/configmagic.keystore | gh secret set ANDROID_KEYSTORE_BASE64 --repo chris2fr/configmagic
```

```bash
gh secret set ANDROID_KEYSTORE_PASSWORD --repo chris2fr/configmagic
```

