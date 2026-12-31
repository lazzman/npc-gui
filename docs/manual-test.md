# Manual acceptance

English | [中文](manual-test.zh.md)

This checklist covers local checks before a release. Each item states an observable expected result.

## Environment

Isolated testing uses a workspace data directory:

~~~bash
export NPC_GUI_DATA_DIR="$PWD/.cache/appdata"
wails dev
~~~

A browser can call the real Go backend at http://localhost:34115. The frontend mock mode starts with pnpm dev.

## Setup

- [ ] Without npc, the application opens the setup page; the download button shows progress and supports cancellation.
- [ ] After download, the setup page shows the version and path and allows the next step.
- [ ] After selecting a local npc, the application runs -version and verifies the version.
- [ ] Invalid files are rejected with a readable error.
- [ ] Automatic detection finds npc on PATH or in the GUI-managed directory.

## Profiles

- [ ] Creating a profile validates required fields.
- [ ] With no profiles, the dashboard link, the profiles page header, and the empty-state manual action each open the editor and allow the first profile to be saved and selected.
- [ ] Filling a second command clears the previous admission key, subprotocol, and proxy if the new command omits them.
- [ ] When importing while editing a profile, keeping the draft preserves its changes. Discarding it selects the first imported profile. A successful import clears the review; retrying a failed import keeps edits without creating duplicates.
- [ ] Pasting ./npc -server="..." -vkey="..." -type="tcp" into the new-profile page fills name, server, vkey, and connection type.
- [ ] A multi-server command fills only the first server and suggests the Import Command flow for batch creation.
- [ ] A server address with multiple comma-separated values is rejected.
- [ ] vkey is masked by default; show and hide work.
- [ ] Saving a profile generates profiles/<id>/npc.conf with 0600 permissions.
- [ ] The preview masks vkey by default; revealing the secret shows plaintext.
- [ ] Exporting configuration opens the system save dialog.
- [ ] Editing a running profile shows the pending-restart state.
- [ ] Pasting an NPS command splits it into multiple profiles without executing the command.
- [ ] Each supplied OS command form—`./npc`, `npc`, `.\npc.exe`, and a Docker run wrapper—imports one quoted `-launch="npc://..."` link into one profile.
- [ ] Launch link import preserves `type=auto`, the path, `subprotocol`, and `admit_key`; the review hides both the admission key and vkey.
- [ ] Duplicate launch parameters, malformed URLs, and mixed `-launch` plus legacy server flags return an error without sensitive values and create no profiles.
- [ ] Unsupported launch query options report their parameter names without their values.
- [ ] Multiple launch links inherit shared proxy and protocol options. An invalid link or malformed numeric option leaves no candidates.
- [ ] After hiding keys, a delayed unmasked preview cannot restore them. A secret-free JSON export contains neither connection key, including keys stored in legacy server address parameters.
- [ ] Duplicate sections and [common] override errors are rejected.

## Processes and state

- [ ] Starting an unreachable server moves state from starting to reconnecting and streams logs.
- [ ] After stop, the process disappears within 5 seconds and the runtime PID file is removed.
- [ ] Two profiles run in parallel with independent state, logs, and PIDs.
- [ ] On a fresh launch, dashboard rows are collapsed. Click a connection or focus its row and press Enter or Space to expand details underneath it. Open another row to close the first, or activate the same row again to collapse it. The process switch does not change the expanded row.
- [ ] At the minimum window size, long names and addresses wrap in the expanded row. The preview shows up to five recent entries for that connection. Open the full logs and return to the dashboard; the same connection remains expanded.
- [ ] After stop, inline details show “未运行” instead of the old PID. A failed connection with a live process still offers Stop.
- [ ] Without the tray, closing the window with running connections asks for confirmation; confirming stops all connections and exits, while cancelling keeps the application running.
- [ ] Selecting follow-system, light, or dark persists across restarts; follow-system changes when the operating system changes appearance.
- [ ] A normal exit leaves no npc processes.
- [ ] Enabling launch at login creates ~/Library/LaunchAgents/com.npcgui.desktop.plist on macOS, an HKCU Run value on Windows, or ~/.config/autostart/npc-gui.desktop on Linux.
- [ ] Starting with --hidden keeps the window hidden (and hides the Dock icon on macOS while the tray is enabled); the tray icon is available and can show the window and restore the Dock icon.
- [ ] On macOS, Windows, and Linux, a single click opens the tray panel and exactly two clicks within the double-click interval open the main window; a rapid triple-click opens only the tray panel. The native menu also provides the panel entry. Check counts, state filters, repeated names, scrolling past eight connections, refresh, settings, and launch at login. Escape dismisses a pending confirmation or error before closing the panel; clicking outside closes only the panel. On macOS, opening the panel does not flash a Dock icon.
- [ ] Toggle a connection from either window and confirm that the other reflects its actual state. Selecting its name in the tray clears dashboard filters and expands the corresponding row in the main window. Canceling stop-all leaves all connections running; confirming it stops them.
- [ ] The tray menu provides start-all, stop-all, per-profile toggle (inline for up to 8 profiles, folded into a submenu when more than 8 exist), launch-at-login toggle, and quit.
- [ ] With close-to-tray enabled, closing the window hides it (and hides the Dock icon on macOS) while npc keeps running; showing the window from the tray or reopening the app restores both the window and Dock icon, and quitting from the tray or macOS Dock stops all processes and exits.
- [ ] Connection errors, recovery, and new client versions produce desktop notifications; disabling notifications stops them.
- [ ] After a forced application exit, the next launch ends the previous npc process during startup and shows no stale-process warning.
- [ ] When a stale process command line cannot be verified, the application does not kill it and only displays a warning.

## Logs

- [ ] All-logs and per-profile logs switch correctly.
- [ ] Level and keyword filters produce correct results.
- [ ] On the dashboard, profile editor and log page, `/` or Cmd/Ctrl+F focuses search, Escape clears it, and shortcuts do not steal focus from an open dialog. At the minimum window size, match navigation does not overlap the search flags.
- [ ] Follow mode and scrolling behave correctly.
- [ ] Clearing affects only the active profile.
- [ ] Exported files match the visible log content.
- [ ] Log files exist with 0600 permissions.

## npc versions

- [ ] Automatic download of the latest npc matches the SHA-256 from the GitHub asset digest.
- [ ] After download, npc -version prints the expected version.
- [ ] Selecting a candidate version switches the active npc.
- [ ] Upstream download failures show a readable error and a retry path.

## Client updates

- [ ] Development builds show disabled and do not access GitHub.
- [ ] Release builds, or a test source configured through NPC_GUI_UPDATE_REPO and NPC_GUI_UPDATE_API, can find a new version.
- [ ] Download progress, cancellation, and checksum errors are reported correctly.
- [ ] Restart-and-update stops connections first; the helper replaces the application and restarts it.
- [ ] The old .old backup exists and restores on replacement failure.
- [ ] macOS AppTranslocation or read-only directories produce a clear message.
- [ ] The update log can be opened from settings.

## Build

Backend tests:

~~~bash
go test ./...
go vet ./...
~~~

Frontend checks and build:

~~~bash
cd frontend
pnpm typecheck
pnpm test
pnpm build
cd ..
~~~

Production packaging:

~~~bash
wails build -clean
~~~

Launch the application:

~~~bash
open build/bin/npc-gui.app
~~~
