# Android — what's already possible vs. what's still needed

## Already working today (no extra work)

`.goreleaser.yml` already cross-compiles a pure-Go `android/arm64` binary of
`usque` (CGO_ENABLED=0, no NDK needed), and it now includes the `gui`
subcommand too. That binary runs fine under Termux: install Termux, copy the
binary in, `./usque register`, `./usque gui --no-browser` and open the
printed `http://127.0.0.1:<port>/` in Chrome. This is a real, working option
*today*, just not a tap-to-open app icon.

## What a real installable APK needs (not done in this session)

A proper Android VPN app — the kind that shows up as "usque" in the app
drawer and routes the whole device's traffic — needs three more pieces, each
a non-trivial chunk of work on its own:

1. **`VpnService`** (Android's system VPN API) to get a TUN file descriptor
   and register the app as the active VPN, written in Kotlin/Java. This
   cannot be done from a plain CLI binary; it's OS-level API only a real
   Android app component can call.
2. **Routing device traffic into usque.** The `usque` binary's own
   `nativetun` mode doesn't run on Android without root (it needs a kernel
   TUN device the app can't create directly). The realistic path — the one
   sing-box/v2rayNG-style Android VPN apps use — is: `VpnService` hands the
   app a TUN fd, a small tun-to-socks shim (e.g. an embedded
   [`hev-socks5-tunnel`](https://github.com/heiher/hev-socks5-tunnel) or
   `tun2socks`) reads/writes that fd and forwards everything into usque's own
   `socks`/`l4-socks` proxy, which is started as a bundled child binary
   exactly like the desktop GUI does.
3. **Packaging**: an Android Studio project (Gradle, `AndroidManifest.xml`
   with the `BIND_VPN_SERVICE` permission, the arm64 usque binary bundled as
   a native library or raw asset, a minimal Kotlin UI reusing the same
   `/api/*` HTTP calls the desktop GUI already exposes — e.g. shown in a
   WebView pointed at `127.0.0.1`).

None of this needs a Mac, and GitHub Actions' `ubuntu-latest` runners come
with the Android SDK preinstalled, so CI can build the APK the same way
`release.yml` already builds the desktop binaries — just not something this
sandbox can compile or test (no Android SDK/emulator here, and some of the
tooling it needs lives on hosts this session's network allowlist blocks).

**If you want this built next**, say so and we'll do it as its own piece of
work — it's a real, separate project (Kotlin + a tun2socks dependency +
Gradle/CI wiring), not a quick follow-up to the desktop GUI.

## iOS

Out of scope for now per your answer earlier. Short version for later: iOS
needs a `NEPacketTunnelProvider` Network Extension (Swift), a Mac with Xcode
to create that extra app target, and either an Apple Developer account
($99/yr) or a free-signing sideload tool (AltStore/SideStore) that re-signs
the app every 7 days without one. GitHub Actions' `macos-latest` runners have
Xcode preinstalled and can build the unsigned app; signing for installation
on your own phone is the part that still needs one of those two options.
