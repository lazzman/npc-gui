---
name: NPC GUI
description: A graphite desktop workspace with inline connection details and an independent tray panel.
colors:
  bg: "#f3f3f5"
  bg-dark: "#1e1e21"
  rail: "#f0f0f2"
  rail-dark: "#232327"
  surface: "#ffffff"
  surface-dark: "#27272c"
  bg-soft-dark: "#242428"
  border: "#dddde4"
  border-dark: "#42424b"
  border-soft: "#ececf0"
  border-soft-dark: "#36363e"
  text: "#1d1d23"
  text-dark: "#efeff2"
  text-3: "#64646f"
  text-3-dark: "#aaaab5"
  selected-bg: "#ebebf0"
  selected-bg-dark: "#36363f"
  switch-off: "#82828f"
  switch-off-dark: "#85858f"
  text-2: "#50505c"
  text-2-dark: "#c5c5cd"
  accent: "#414250"
  accent-dark: "#d5d6e4"
  accent-btn: "#212127"
  accent-btn-dark: "#e4e4ea"
  accent-btn-hover: "#383841"
  accent-btn-hover-dark: "#ffffff"
  accent-on: "#ffffff"
  accent-on-dark: "#222228"
  ink: "#212127"
  ink-dark: "#efeff3"
  ink-on: "#ffffff"
  ink-on-dark: "#202025"
  ok: "#18724a"
  ok-dark: "#81c8a2"
  ok-soft: "#eaf3ee"
  ok-soft-dark: "#283830"
  warn: "#835b1a"
  warn-dark: "#e1bd7c"
  error: "#a33f36"
  error-dark: "#eda297"
  error-soft: "#faefed"
  error-soft-dark: "#3d2c2c"
  info: "#3d627c"
  info-dark: "#a0bbd4"
typography:
  page-title:
    fontFamily: "-apple-system, BlinkMacSystemFont, \"Segoe UI\", \"PingFang SC\", \"Hiragino Sans GB\", \"Microsoft YaHei\", \"Noto Sans CJK SC\", sans-serif"
    fontSize: "23px"
    fontWeight: 650
    lineHeight: 1.15
    letterSpacing: "-0.01em"
  first-use-title:
    fontFamily: "-apple-system, BlinkMacSystemFont, \"Segoe UI\", \"PingFang SC\", \"Hiragino Sans GB\", \"Microsoft YaHei\", \"Noto Sans CJK SC\", sans-serif"
    fontSize: "20px"
    fontWeight: 620
  connection-name:
    fontFamily: "-apple-system, BlinkMacSystemFont, \"Segoe UI\", \"PingFang SC\", \"Hiragino Sans GB\", \"Microsoft YaHei\", \"Noto Sans CJK SC\", sans-serif"
    fontSize: "14.5px"
    fontWeight: 620
  body:
    fontFamily: "-apple-system, BlinkMacSystemFont, \"Segoe UI\", \"PingFang SC\", \"Hiragino Sans GB\", \"Microsoft YaHei\", \"Noto Sans CJK SC\", sans-serif"
    fontSize: "14px"
    fontWeight: 400
    lineHeight: 1.5
    fontFeature: "\"tnum\""
  button:
    fontFamily: "-apple-system, BlinkMacSystemFont, \"Segoe UI\", \"PingFang SC\", \"Hiragino Sans GB\", \"Microsoft YaHei\", \"Noto Sans CJK SC\", sans-serif"
    fontSize: "13px"
    fontWeight: 600
    lineHeight: 1
  metadata:
    fontFamily: "-apple-system, BlinkMacSystemFont, \"Segoe UI\", \"PingFang SC\", \"Hiragino Sans GB\", \"Microsoft YaHei\", \"Noto Sans CJK SC\", sans-serif"
    fontSize: "12px"
  mini-log:
    fontFamily: "\"JetBrains Mono\", \"SFMono-Regular\", ui-monospace, Menlo, Consolas, \"Liberation Mono\", monospace"
    fontSize: "12px"
    lineHeight: 1.6
    fontFeature: "\"tnum\""
rounded:
  sm: "7px"
  md: "10px"
  lg: "13px"
  tray-list: "11px"
  switch: "11px"
spacing:
  tight: "6px"
  compact: "8px"
  inline: "10px"
  group: "12px"
  stack: "16px"
  panel-pad: "20px"
components:
  button-primary:
    backgroundColor: "{colors.accent-btn}"
    textColor: "{colors.accent-on}"
    typography: "{typography.button}"
    rounded: "{rounded.sm}"
    height: "36px"
    padding: "0 14px"
  button-primary-hover:
    backgroundColor: "{colors.accent-btn-hover}"
  button-secondary:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    typography: "{typography.button}"
    rounded: "{rounded.sm}"
    height: "36px"
    padding: "0 14px"
  button-ghost:
    textColor: "{colors.text-2}"
    typography: "{typography.button}"
    rounded: "{rounded.sm}"
    height: "36px"
    padding: "0 14px"
  button-danger:
    backgroundColor: "{colors.error-soft}"
    textColor: "{colors.error}"
    typography: "{typography.button}"
    rounded: "{rounded.sm}"
    height: "36px"
    padding: "0 14px"
  badge-ok:
    backgroundColor: "{colors.ok-soft}"
    textColor: "{colors.ok}"
    rounded: "{rounded.sm}"
    height: "22px"
    padding: "0 7px"
  input:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    typography: "{typography.body}"
    rounded: "{rounded.sm}"
    height: "38px"
    padding: "8px 11px"
  nav-current:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    rounded: "{rounded.sm}"
    height: "37px"
    padding: "0 10px"
  connection-list:
    backgroundColor: "{colors.surface}"
    rounded: "{rounded.lg}"
  connection-row:
    backgroundColor: "{colors.surface}"
    height: "76px"
  connection-row-expanded:
    backgroundColor: "{colors.selected-bg}"
  switch-off:
    backgroundColor: "{colors.switch-off}"
    rounded: "{rounded.switch}"
    height: "22px"
    width: "36px"
    padding: "2px"
  switch-on:
    backgroundColor: "{colors.ink}"
  tray-list:
    backgroundColor: "{colors.surface}"
    rounded: "{rounded.tray-list}"
  tray-row:
    height: "44px"
    padding: "0 14px"
  tray-switch:
    height: "20px"
    width: "32px"
---

# Design System: NPC GUI

## Overview
**Creative North Star: "The Graphite Connection Desk"**

“清单和详情” keeps connection details in the list. Use the left rail to navigate and filter, the row to inspect a connection, and its switch to control the process. The interface uses Simplified Chinese and preserves the NPC mark.

Cool grays, thin rules, and modest corners make NPC GUI feel like a desktop utility. The independent tray window uses the same row vocabulary without reproducing the full workspace.

**Key Characteristics:**
- A left rail and one ruled connection list with inline details, never a separate right pane.
- Neutral selection and process controls; labeled dots and notices carry operational color.
- Native sans for commands and labels, tabular numerals for counts, and monospace for logs and code.
- An independent tray window with the same connection vocabulary and tighter row spacing.

## Colors
Use cool pale gray for the light workspace and charcoal for the dark workspace. Map roles through [the theme tokens](frontend/src/styles/tokens.css), not hard-coded colors. The shell uses `--bg` and `--rail`; the list, active navigation, and inline details use `--surface`. The expanded row and active state filter use `--selected-bg`. Use `--text` for content and `--text-3` for secondary metadata.

- **Primary actions and focus:** `--accent-btn` with `--accent-on` for filled actions; `--accent` for keyboard focus and links. Graphite actions invert in dark mode.
- **Operational states:** `--ok` for online, `--warn` for pending or caution, `--error` for abnormal, and `--info` for stopping in the connection list; inactive states use a neutral dot. Use the matching soft fill and border for state banners and badges. Protocol labels stay neutral.
- **Appearance:** Light, dark, and follow-system resolve to the same semantic token names; the tray follows the saved application preference.

**The Two Signals Rule.** A labeled dot reports connection health. The monochrome switch reports whether the process is active; on does not mean online.

## Typography
The UI uses `--font-sans`: platform sans with PingFang SC, Hiragino Sans GB, Microsoft YaHei, and Noto Sans CJK SC fallbacks. Page headings are 23px/650; the first-use title is 20px/620. The dashboard and inline details headings are deliberately small (14px/600–620), close to the 14px/1.5 body. Connection names are 14.5px/620; buttons, state text, labels, and supporting metadata cluster at 12–13px.

Use tabular numerals for live counts and telemetry. Use `--font-mono` (JetBrains Mono with platform monospace fallbacks) for logs and code, not for ordinary Chinese UI copy. The inline log preview uses 12px/1.6.

## Layout
- **Main window:** At 1440px, the rail is approximately 222px; it contracts to 172px at the 1040 × 680 Wails minimum. The dashboard fills the remaining space up to 1280px, with one scroll area for the list and details. The brand and dashboard headers use a 62px rhythm; pane gutters scale from 16px to 26px.
- **Compact layouts:** At 900px and below, stack the runtime and configuration groups and omit collapsed-row uptime and failure summaries. At 660px and below, place four destinations in bottom navigation and move the state filters above the list. At 480px and below, reduce rows to 68px and place the expanded address and log messages on separate lines. These compact layouts are below the native main-window minimum.
- **Tray:** A separate, frameless, non-resizable, always-on-top window on macOS, Windows, and Linux, 428px wide. The height at opening reserves room for one to seven 44px rows (232–496px, depending on profile count); overflow scrolls inside the list. At 360px and below the tray stylesheet tightens tabs, row gaps, and side padding.

## Elevation & Depth
Use `--border` for region boundaries and `--border-soft` for row and log separators. The workspace and tray list are flat; selection adds a neutral fill, not a shadow. `--shadow-sm` is `none`. Popovers use `--shadow-md` (12px offset, 32px blur); dialogs use the theme scrim and `--shadow-lg` (22px offset, 64px blur). Both shadows deepen in dark mode.

**The Surface First Rule.** Separate persistent regions with tone and rules; reserve visible depth for transient layers.

## Shapes
Shared radii are 7px for buttons, inputs, and navigation, 10px for panels and dialogs, and 13px for the dashboard list. The tray list uses 11px. Keep switches pill-shaped and dots circular; the desktop connection and tray dots measure 7px. Details are part of the connection row, not a separate card.

## Components
- **Navigation and filters.** Main destinations are icon plus label. Use a bordered surface for the current destination and a neutral tint for the selected status filter. Keep theme and shortcut controls separate in the rail footer. In the tray use four counted, pressed-state filters: `全部`, `在线`, `异常`, `已停止`.
- **Buttons and inputs.** Regular buttons have a 36px minimum height; compact actions use 30px. Use solid graphite for primary actions, a bordered surface for secondary actions, ghost treatments for utilities, and a soft error fill for destructive confirmations. Buttons shift down 1px when pressed and dim when disabled. The dashboard search field is 31px high and up to 205px wide. Standard inputs have a 38px minimum height, a stronger control border, an accent focus ring, and an error border when invalid. Keep the shared 2px keyboard focus outline on controls that do not provide their own indicator.
- **Connection row.** Use one ruled list, 76px minimum per desktop row. Pair name and neutral protocol with a secondary line for written state, dot, and server. Place the disclosure chevron before the name. Use a native button with `aria-expanded` and `aria-controls` to reveal details. Allow start/stop through the separate switch and surface pending restart when relevant.
- **Process switch.** A labeled `role="switch"` with `aria-checked`; 36 × 22px with a 16px thumb, or 32 × 20px with a 14px thumb in the tray. The off track and border use `--switch-off` with a `--surface` thumb. On uses `--ink` with an `--ink-on` thumb. Enabled hover changes the border; busy and start/stop transitions disable the control. Shared transitions use 160ms with an ease-out curve and respect reduced motion.
- **Inline details.** Rows start collapsed. Expand one connection at a time, wrapping its full name and address in the row. Align edit and restart actions with the detail heading. Group three runtime values and three settings above the latest five log entries. Show time and level once per entry, wrap up to three lines per message and link to the full logs. An error uses a tinted explanation with a recovery hint and a link to the filtered logs.
- **Tray rows and batch actions.** Use a compact name, dot, protocol, written state, and switch. Selecting the name expands the matching row in the main window. Rows, filter tabs, and batch actions are visually distinct; batch start/stop applies to all profiles, not just the current filter. Confirm stop-all, and separate launch at login and quit in the footer.

## Do's and Don'ts
### Do:
- **Do** pair the state dot with a written status, keep the process switch independently focusable, and use named controls for icon-only actions.
- **Do** use the same theme roles in both windows; follow the OS when `系统` is selected.
- **Do** distinguish first-use, no-results, busy, and failed states. Put a concrete recovery action near the problem.

### Don't:
- **Don't** turn protocols, navigation, selected rows, or on/off switches into a rainbow of status colors.
- **Don't** replace the compact workspace with a KPI strip, a card per connection, or a floating imitation of the native tray window.
- **Don't** include real vkeys, credentials, or user-specific server addresses in examples or component previews.
