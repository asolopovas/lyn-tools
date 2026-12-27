# Lyn

Fast desktop launcher for Windows and Linux.

Lyn indexes project folders, apps, VS Code workspaces, and VS Code recent projects, then opens them from a global hotkey.

Version: `0.1.10`

## Features

- Project, app, VS Code workspace, and VS Code recent indexing.
- SQLite cache, filesystem watching, and usage-based ranking.
- Global hotkey, tray, startup, and hidden-background support.
- Open, reveal, VS Code, and terminal launch actions.
- Windows WSL root support.

## Requirements

- Go 1.26+
- pnpm 11+
- Wails v2.12+
- `just`
- WebView2 runtime on Windows
- NSIS for Windows installers
- Docker for Windows-built `.deb` packages

`just check` and `just install` install their own remaining toolchain (`staticcheck`, the Playwright browser, and on Linux the native GTK/WebKit build libraries) on first run.

## Usage

```bash
just tidy
just start
```

Config: `~/.config/lyn/lyn.json`. Use `lyn.example.json` as a starter. Settings separates project search folders (scan for projects inside them) from individual folders (open any folder directly in VS Code). Individual folders also appear in the `{` project search. Linux paths remain local; unlabeled WSL roots from older Linux settings are restored to local search folders. On Windows, WSL roots may be UNC paths like `\\wsl.localhost\Ubuntu\home\you\src` or Linux paths like `/home/you/src`.

### Wayland

The global hotkey uses X11 and does not reach Lyn under Wayland compositors. Bind a compositor shortcut to `lyn --toggle`, which toggles the running launcher or starts it when none is running. In Hyprland:

```ini
bind = ALT, D, exec, lyn --toggle
```

## Diagnostics

```bash
lyn --debug
lyn --debug-log <path>
```

Default debug log: `lyn/debug.log` under the user cache directory (`%LOCALAPPDATA%\lyn\debug.log` on Windows). Trace `hotkey.*`, `window.*`, `frontend.*`, `launch.*`, and `scan.*` entries.

## Development

```bash
just format
just check
just build
just scan
```

`just install` installs locked frontend dependencies, builds the app, and installs the resulting binary. On Linux it first installs any missing native build libraries (GTK3, WebKit2GTK, Ayatana AppIndicator) via the system package manager.

`just check` runs the full gate for the host OS. The GitHub Actions `CI` workflow runs it on both Linux and Windows, so Windows-only behavior (native path semantics, build-tagged code) is validated from a Linux checkout without a local Windows machine; those host-specific tests skip locally off Windows.

Read `AGENTS.md` and `ARCHITECTURE.md` before structural changes. Use checked-in execution plans for complex work.

## Release

Windows packaging signs `lyn.exe` and the `lyn-hook.exe` broker, so run the one-time elevated setup first. It creates the dev code-signing certificate and grants your user read access to its private key so later releases sign without elevation:

```bash
just dev-sign-setup
```

```bash
just release-patch
just release-minor
just release-major
```

Each `release-*` is `just release` with the matching bump: it bumps the version, runs `just check` and `just build`, packages the Windows installer and the Linux `.deb` (built in Docker), commits, tags, and publishes through GitHub CLI. Packages land under `releases/`. Add `--no-push` to stop before publishing or `--dry-run` to preview. Runs are idempotent: an interrupted release can be re-run with the same command without double-bumping or duplicating the commit, and `--force` moves an existing tag and replaces its GitHub release.

## License

MIT. See `LICENSE`.
