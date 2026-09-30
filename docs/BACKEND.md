# Backend

Part of the [architecture map](../ARCHITECTURE.md).

[`lyn/app.go`](../lyn/app.go) is the Wails-facing facade and lifecycle/config orchestrator. Its exported methods preserve the frontend wire contract and delegate behavior to concrete collaborators:

- [`lyn/project_service.go`](../lyn/project_service.go) owns the store, search index, serialized scans, refreshes, launch usage, native launch selection, and launch-target resolution.
- [`lyn/window_controller.go`](../lyn/window_controller.go) owns visibility, focus sequencing and retries, auto-hide suppression, window mode, and quit state.
- Lifecycle/config orchestration owns hotkey, watcher, tray, startup, and collaborator initialization and teardown.

Domains live in `config`, `cache`, `project`, `scanner`, `apps`, `vscode`, and `watcher` files under [`lyn/`](../lyn).

- The backend owns all indexing, search, typo-tolerant matching, workspace filtering, and ranking. The frontend never ranks.
- SQLite stores cached items and launch usage. All SQLite access stays in Go, including VS Code `state.vscdb` reads.

## Close-to-tray

- Closing the launcher window minimizes to tray. The only exit is the tray menu (or a restart/elevation hand-off).
- Quit/restart/elevation route through `windowController.requestQuit`, which sets `quitting` before `runtime.Quit`.
- One tray icon means one launcher process. The launcher (not the settings window) takes a Wails `SingleInstanceLock`; a second launch surfaces the running window via `App.Show` and exits. Restart spawns the replacement with `--await-exit <pid>`; `WaitForPriorInstance` blocks until the old process exits and frees the mutex before Wails reacquires it.
- Autostart is installer-owned: the NSIS installer writes the per-machine `HKLM\...\Run\Lyn` entry. `startup.Configure` skips the per-user `HKCU` entry (and clears any stale one) when that `HKLM` entry exists, so login never starts two launchers.
- `App.BeforeClose` (`OnBeforeClose`) handles Wails closes and is the Linux path.
- Windows `WM_SYSCOMMAND`/`SC_CLOSE` bypasses `OnBeforeClose`, so `installWindowsCloseToTray` ([`lyn/window_windows.go`](../lyn/window_windows.go)) subclasses the window proc to intercept `WM_CLOSE` and `SC_CLOSE`.
- The settings window closes normally.

## Hide-path threading (Windows)

`runtime.WindowHide` called from a goroutine blocks on a cross-thread `ShowWindow` and can deadlock. Two rules prevent it:

- Hide paths (`Hide`, `Toggle`, `hideAfterFocusLoss`) release the window controller mutex before calling `windowHide`.
- The close interceptor dispatches `minimizeToTray` on a goroutine and returns immediately.

`windowHide` is a package var so this stays regression-tested.

## Ranking

- Order: match quality, then kind tier, then usage count, last launch time, name, path.
- Kind tiers (`kindRank`): `.code-workspace` first, then everything else (local projects, apps, WSL/non-SSH recents), then VS Code SSH-remote (`vscode-remote://ssh-remote+`), then system commands last.
- Empty query lists workspaces first, power commands last.
- The default (non-shortcut) list shows apps, system commands, and only the project folders, workspaces, and recents launched at least once. The workspace shortcut (`{`, `UI.WorkspaceQueryShortcut`) lists every folder, workspace, and recent (apps and commands excluded) so an unopened one is reachable to open the first time. When the shortcut is disabled, the default list shows everything.
- Log Out / Restart / Shut Down are virtual `system-command` results (`lyn:system:{logout,restart,shutdown}`), added in memory by `indexProjects` and never saved. Opening the store also clears any stale rows as a safeguard. Linux power actions use systemd, and logout terminates only the active `XDG_SESSION_ID` through logind.
- Launch maps them to the real OS command (`shutdown.exe`, `systemctl`/`loginctl`, `osascript`). Windows runs `shutdown.exe` hidden.
- On Linux, `systemCommandsFor` also adds CLI sysadmin tools (`lyn:system:admin:{monitor,logs,services,network,firewall,disk}`) as `system-command` results. The command bodies live only in `lyn/sysadmin/lyn-sysadmin.sh` (embedded, extracted to the cache dir at startup by `installSystemToolsScript`); launch opens `x-terminal-emulator -e <script> <tool>`, so the launcher never holds the command strings. The script keeps the terminal open and reports any missing tool.

## Scanning and detection

- `scanner.roots` discovers projects recursively; `scanner.folders` indexes individual folders directly without requiring project markers or scanning their children. Individual entries take precedence over detected project kinds so VS Code opens the selected folder directly. Both participate in project search and filesystem watching.
- Limited by configured roots, depth, concurrency, timeout, and ignored folders. Each scan replaces the cache it owns.
- The watcher waits 200ms after events settle and runs at most one rescan per `watcherMinScanInterval` (5s). The watch set includes busy files like `state.vscdb`, so this limit stops constant rescans.
- [`lyn/path.go`](../lyn/path.go) is the single home for path include/skip controls (traversal skips, packaged-dependency and Windows `Startup` folders, system-dir containment). Scanner/watcher/apps/vscode delegate to it. Tests in [`lyn/path_test.go`](../lyn/path_test.go).
- Ignored folders: build/dependency dirs (`node_modules`, `vendor`, `dist`, `wp-includes`, `uploads`, ...) and versioned package-store entries (any `@<digit>`, e.g. `accepts@1.3.8`).
- Finding a project does not stop the scan inside it. The scan keeps going (skipping ignored folders) to find nested `.code-workspace` files. Project markers in nested folders are not added as separate projects.
- Detection markers, highest priority first: WordPress, Laravel, Go, Node, Rust, then any `.git` repo. Only real `.code-workspace` files count as the `vscode-workspace` kind. A bare `.vscode` folder is not a workspace.
- Dedup keys are case-insensitive for Windows drive paths (`C:\` == `c:\`). Remote (`vscode-remote://`) and Unix/UNC paths keep original casing.
- Unreachable roots (missing, offline share, permission error) are reported by `ScanProjects` and logged `scan.root.skip`. A scan with skipped roots merges into the cache instead of replacing it.
- App names containing `install`, `uninstall`, or `setup` (installer and repair shortcuts) are excluded (`applicationNameAllowed`).
- Application discovery is split between [`lyn/apps.go`](../lyn/apps.go), [`lyn/apps_windows_source.go`](../lyn/apps_windows_source.go), and [`lyn/apps_linux_source.go`](../lyn/apps_linux_source.go). Platform source filenames deliberately avoid Go's `_<goos>.go` constraint so every parser remains testable on every host.
- On Windows, `windowsSystemTools` adds common system and admin tools (Control Panel, Task Manager, Device Manager, Services, Event Viewer, Disk/Computer Management, Registry Editor, Task Scheduler, Performance Monitor, System Information/Configuration, Settings) as `app` entries pointing at their real `%SystemRoot%` paths, so they launch and resolve icons like any app. Settings uses the `ms-settings:` URI. Entries whose file is absent are skipped, and discovered duplicates dedupe by name.
- Windows packaged apps are discovered through the registered Start-app list because standard users cannot enumerate `%ProgramFiles%\WindowsApps`. App icons resolve through `App.Icon`; packaged apps (`shell:AppsFolder\…`) resolve through the Windows shell namespace, while filesystem apps use `SHGetFileInfo`. Resolved icons are validated and atomically cached as PNG under the cache `icons` dir, duplicate frontend loads are coalesced, and failed image decoding falls back to an app glyph.
