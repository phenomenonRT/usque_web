# usque gui

A local web-based control panel for usque, added as a new `usque gui` subcommand.

## Why a local web server instead of a native GUI toolkit?

- One HTML/JS page (embedded in the binary via `go:embed`, so no internet
  access or external files needed) works identically on Windows, Linux and
  macOS — no per-platform GUI toolkit, no CGO, no extra build tooling.
- It drives the *existing* `usque` subcommands (`register`, `socks`,
  `http-proxy`, `l4-socks`, `l4-http-proxy`, `nativetun`) as a child process,
  instead of re-implementing their logic. Every current and future usque CLI
  flag (including `--bypass` / `--http2`) is automatically available; the GUI
  never drifts out of sync with the CLI.
- The same HTTP API can later be shown inside a native window (Wails/webview)
  or an Android WebView instead of the system browser — the backend does not
  need to change for that.

## Usage

```
usque gui
```

This starts an HTTP server on `127.0.0.1` (random free port by default, or
pick one with `--gui-port`), opens it in your default browser, and from there
you can:

1. Register a new WARP account (if `config.json` doesn't exist yet).
2. Pick a mode (SOCKS5 / HTTP proxy / L4 variants / native TUN) and optionally
   enable `--bypass` (DPI/TSPU evasion) or `--http2`.
3. Connect / disconnect, and watch the live log.

Flags:

- `--gui-port <n>` — fixed port instead of a random one.
- `--no-browser` — just print the URL instead of auto-opening a browser
  (useful on a headless box, or if you want to open it on another device on
  the same network by binding differently — not done by default, since the
  server only listens on 127.0.0.1 for safety).

## Files

- `process.go` — `Manager`: starts/stops the child `usque <mode>` process,
  buffers its log output, and tracks status.
- `server.go` — the HTTP API (`/api/register`, `/api/connect`,
  `/api/disconnect`, `/api/status`, `/api/logs`) plus the embedded static
  files.
- `web/` — the one-page UI (vanilla HTML/CSS/JS, no build step, no
  dependencies).

## Known limitation

`nativetun` mode needs root/Administrator privileges (same as running it from
the CLI directly) — the GUI does not elevate itself. Run `usque gui` itself
with `sudo`/as Administrator if you want to offer that mode, or stick to
`socks`/`http-proxy`/the L4 modes, which don't need elevated privileges.
