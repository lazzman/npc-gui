---
name: NPC GUI
description: Vermilion obi-strip command workspace and ruled tunnel ledger for managing isolated NPS reverse-tunnel processes.
colors:
  vermilion-obi: "#b83211"
  vermilion-obi-hover: "#9a280d"
  vermilion-accent: "#b33010"
  vermilion-soft: "#fceae4"
  saffron-marker: "#e09a19"
  studio-chalk: "#f1f1ef"
  chalk-soft: "#e7e7e3"
  paper-surface: "#ffffff"
  surface-recessed: "#ebebea"
  obsidian-ink: "#171614"
  graphite-secondary: "#48443d"
  stone-muted: "#57534a"
  ledger-rule: "#cbc9c2"
  ledger-rule-soft: "#dedcd6"
  on-ink: "#ffffff"
  carbon-ground-dark: "#121316"
  carbon-surface-dark: "#1b1d22"
  vermilion-obi-dark: "#b83515"
  vermilion-accent-dark: "#f07655"
  warm-chalk-dark: "#f3eee4"
  saffron-dark: "#f0b132"
  signal-online: "#136b47"
  signal-warn: "#8a5406"
  signal-error: "#b42614"
  signal-info: "#1d4f91"
  proto-tls: "#157a52"
  proto-quic: "#1d4ed8"
  proto-wss: "#c83b18"
  proto-kcp: "#b06708"
  proto-tcp: "#475569"
typography:
  display:
    fontFamily: "\"Archivo\", -apple-system, BlinkMacSystemFont, \"PingFang SC\", \"Hiragino Sans GB\", \"Microsoft YaHei\", \"Noto Sans SC\", sans-serif"
    fontSize: "clamp(38px, 4.4vw, 60px)"
    fontWeight: 800
    lineHeight: 1.04
    letterSpacing: "-0.03em"
  metric:
    fontFamily: "\"Archivo\", -apple-system, BlinkMacSystemFont, \"PingFang SC\", \"Hiragino Sans GB\", \"Microsoft YaHei\", \"Noto Sans SC\", sans-serif"
    fontSize: "46px"
    fontWeight: 800
    lineHeight: 1
    letterSpacing: "-0.03em"
    fontFeature: "\"tnum\""
  headline:
    fontFamily: "\"Archivo\", -apple-system, BlinkMacSystemFont, \"PingFang SC\", \"Hiragino Sans GB\", \"Microsoft YaHei\", \"Noto Sans SC\", sans-serif"
    fontSize: "26px"
    fontWeight: 800
    lineHeight: 1.15
    letterSpacing: "-0.025em"
  title:
    fontFamily: "\"Archivo\", -apple-system, BlinkMacSystemFont, \"PingFang SC\", \"Hiragino Sans GB\", \"Microsoft YaHei\", \"Noto Sans SC\", sans-serif"
    fontSize: "15px"
    fontWeight: 800
    lineHeight: 1.25
    letterSpacing: "-0.01em"
  body:
    fontFamily: "\"Archivo\", -apple-system, BlinkMacSystemFont, \"Segoe UI\", \"PingFang SC\", \"Hiragino Sans GB\", \"Microsoft YaHei\", \"Noto Sans SC\", sans-serif"
    fontSize: "14px"
    fontWeight: 400
    lineHeight: 1.5
  label:
    fontFamily: "\"Archivo\", -apple-system, BlinkMacSystemFont, \"Segoe UI\", \"PingFang SC\", \"Hiragino Sans GB\", \"Microsoft YaHei\", \"Noto Sans SC\", sans-serif"
    fontSize: "12.5px"
    fontWeight: 700
    lineHeight: 1.4
  mono:
    fontFamily: "\"JetBrains Mono\", \"SFMono-Regular\", ui-monospace, Menlo, Consolas, \"Liberation Mono\", monospace"
    fontSize: "12px"
    fontWeight: 400
    lineHeight: 1.65
    fontFeature: "\"tnum\""
rounded:
  sm: "3px"
  md: "4px"
  lg: "6px"
  xl: "8px"
spacing:
  xs: "6px"
  sm: "10px"
  md: "16px"
  lg: "20px"
  xl: "32px"
  obi: "64px"
components:
  obi-command-band:
    backgroundColor: "{colors.vermilion-obi}"
    textColor: "{colors.on-ink}"
    height: "{spacing.obi}"
    padding: "0 32px"
  obi-nav-active:
    backgroundColor: "{colors.obsidian-ink}"
    textColor: "{colors.on-ink}"
    padding: "0 18px"
  obi-cta:
    backgroundColor: "{colors.obsidian-ink}"
    textColor: "{colors.on-ink}"
    rounded: "{rounded.sm}"
    height: "36px"
    padding: "0 14px"
  button-primary:
    backgroundColor: "{colors.vermilion-obi}"
    textColor: "{colors.on-ink}"
    typography: "{typography.body}"
    rounded: "{rounded.sm}"
    height: "36px"
    padding: "0 14px"
  button-primary-hover:
    backgroundColor: "{colors.vermilion-obi-hover}"
  button-secondary:
    backgroundColor: "{colors.paper-surface}"
    textColor: "{colors.obsidian-ink}"
    typography: "{typography.body}"
    rounded: "{rounded.sm}"
    height: "36px"
    padding: "0 14px"
  button-ink:
    backgroundColor: "{colors.obsidian-ink}"
    textColor: "{colors.on-ink}"
    typography: "{typography.body}"
    rounded: "{rounded.sm}"
    height: "36px"
    padding: "0 14px"
  input:
    backgroundColor: "{colors.paper-surface}"
    textColor: "{colors.obsidian-ink}"
    typography: "{typography.body}"
    rounded: "{rounded.sm}"
    height: "38px"
    padding: "8px 11px"
  panel:
    backgroundColor: "{colors.paper-surface}"
    textColor: "{colors.obsidian-ink}"
    rounded: "{rounded.md}"
    padding: "20px"
  status-stamp:
    backgroundColor: "{colors.surface-recessed}"
    textColor: "{colors.graphite-secondary}"
    typography: "{typography.label}"
    rounded: "{rounded.sm}"
    height: "24px"
    padding: "0 8px"
  route-row-selected:
    backgroundColor: "{colors.obsidian-ink}"
    textColor: "{colors.on-ink}"
    padding: "15px 18px"
---

# Design System: NPC GUI

## Overview
**Creative North Star: "侧标工作台" (Vermilion Obi Command Band)**

"侧标工作台" draws from Japanese vinyl sleeve obi strips and printed editorial discography indexes: a single high-chroma vermilion command band spans the top edge of the window, holding global navigation, live tunnel telemetry, theme controls, and the quick-import action so the entire canvas below belongs to tunnel operations. This architecture rejects the conventional left-sidebar SaaS admin template and muted violet-gray dashboard chrome in favor of an unmistakable horizontal band above a crisp, ink-ruled ledger.

Below the obi band, the workspace behaves like a high-contrast technical ledger printed on studio chalk (`#f1f1ef`) in light mode and matte carbon (`#121316`) in dark mode. Giant tabular numerals announce active tunnel capacity without boxed KPI cards; full-width ruled rows map each local `npc` process across an industrial protocol color bar to its remote NPS server; and selecting any row spotlights it in solid obsidian (or vermilion-framed slate in dark mode) while updating the adjacent inspector and live log tail.

Both light and dark themes carry full obi-band commitment across long daylight and evening sessions, preserving accessible contrast across warm-chalk ink (`#171614` light / `#f3eee4` dark), hairline dividers, and paired semantic state stamps.

**Key Characteristics:**
- A 64px full-bleed vermilion obi command band replaces the traditional desktop sidebar; below 560px, navigation docks to a 4-tab obsidian bottom bar.
- Warm studio chalk (`#f1f1ef`) and matte carbon (`#121316`) grounds pair with 1.5px–2px ink rules instead of drop-shadowed cards.
- Self-hosted `Archivo` carries display numerals, titles, and UI copy; self-hosted `JetBrains Mono` aligns endpoints, PIDs, commands, and live logs.
- Five operational signatures govern scanning: oversized tabular headline counts, industrial protocol color bars, ranked status rings, active-row spotlighting, and explicit local-to-remote route lines with inline error stamps.

## Colors
The palette anchors high-chroma vermilion and obsidian ink against warm studio chalk in light mode, remapping the structural canvas to matte carbon and warm chalk ink in dark mode while keeping the vermilion obi band intact.

### Primary
- **Vermilion Obi (`#b83211` light / `#b83515` dark):** Full-bleed top command band (`--obi-bg`), onboarding visual panel, and primary call-to-action buttons (`--accent-btn`, `#c83b18` dark). Hover deepens to `#9a280d` (`#9f290c` on obi, `#df4822` on dark buttons).
- **Vermilion Accent (`#b33010` light / `#f07655` dark):** Inline links, keyboard focus outlines, and form focus borders (`--accent`), paired with Vermilion Soft (`#fceae4` light / `#3a1f19` dark) for subtle highlights and 3px focus halos. Selection frames in dark mode use neutral Warm Chalk (`#d8d1c4` over `#262a33`) rather than red/vermilion so active selection never collides with error borders.

### Secondary
- **Saffron Marker (`#e09a19` light / `#f0b132` dark):** Active navigation bottom bar inside the obi strip (`#e5a01a` light / `#f0b132` dark), onboarding accent highlight on obsidian, and active-row `AUTO` chips. Never use saffron as a generic background fill on light chalk.

### Semantic States
- **Signal Online (`#136b47` light / `#4ee0a0` dark):** Connected tunnels (`online`), ready indicators, and saved confirmations; paired with soft fill (`#e2f3ea` / `#142f24`) and border (`#7ec2a2` / `#265d46`).
- **Signal Warn (`#8a5406` light / `#f2be5c` dark):** Transitional states (`starting`, `running`, `reconnecting`), pending restarts, and missing-binary notices; paired with `#fbf0d6` / `#332713` fill and `#deb664` / `#70511e` border.
- **Signal Error (`#b42614` light / `#ff8873` dark):** Runtime failures (`error`), danger actions, diagnostic strips, and validation messages; paired with `#fdeae5` / `#3b1c18` fill and `#df8b7c` / `#80362c` border.
- **Signal Info (`#1d4f91` light / `#7cb5ff` dark):** `stopping` state and neutral diagnostic metadata; paired with `#e5effc` / `#182940` fill and `#8eb2df` / `#2f5482` border.

### Protocol Color Bars
Compact `10px × 6px` industrial color bars inside `.proto-chip` badges distinguish transport modes at a glance:
- **TLS (`#157a52` light / `#3be39b` dark):** Emerald bar for encrypted TLS tunnels.
- **QUIC (`#1d4ed8` light / `#7cb5ff` dark):** Cobalt bar for QUIC transport.
- **WSS / WS (`#c83b18` light / `#ff8873` dark):** Vermilion bar for WebSocket and WebSocket + TLS.
- **KCP (`#b06708` light / `#f2be5c` dark):** Ochre bar for KCP transport.
- **TCP / HTTP / HTTPS (`#475569` light / `#a4b0c2` dark):** Slate bar for plain TCP and HTTP modes.
- **Auto (`#171614` light / `#f3eee4` dark):** Ink bar for automatic transport negotiation (`auto`).

### Neutral
- **Light Mode:** Studio Chalk ground (`#f1f1ef`), Chalk Soft telemetry/header strips (`#e7e7e3`), Paper Surface (`#ffffff`), Recessed Surface (`#ebebea`), Obsidian Ink (`#171614`) for primary text, structural borders, and spotlighted rows, Graphite Secondary (`#48443d`), Stone Muted (`#57534a`), Ledger Rule (`#cbc9c2`), and Soft Rule (`#dedcd6`).
- **Dark Mode:** Matte Carbon ground (`#121316`), Carbon Soft (`#18191e`), Carbon Surface (`#1b1d22`), Elevated Slate (`#22252c`), Selected Row Slate (`#262a33` with `#d8d1c4` warm-chalk frame), Warm Chalk Ink (`#f3eee4`), Secondary (`#ccc5b8`), Muted (`#aba496`), Rule (`#3d414e`), Soft Rule (`#2b2e38`), Control Border (`#63697a` for ≥3:1 non-text input contrast), and Strong Rule (`#767c8d`).

**The Obi Band Anchors the Frame Rule.** Keep high-chroma vermilion concentrated on the top obi command band, primary action triggers, and the onboarding split panel; let chalk, carbon, and obsidian ink hold the working ledger quiet so runtime alerts stand out immediately.

**The Hue Plus Shape Signal Rule.** Never encode tunnel state by color alone; pair every semantic hue with an explicit Chinese status label, ranked ring/dot geometry, or diagnostic stamp.

## Typography
**Display & UI Font:** Self-hosted variable `Archivo` (`500–800` weights, latin and latin-ext `.woff2` bundled in `frontend/src/assets/fonts/`) with platform and Simplified Chinese fallbacks (`-apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", "Noto Sans SC", sans-serif`). Heavy `800` display weights give numerals, headers, and section titles sharp editorial presence without ornamental serifs.

**Monospace Font:** Self-hosted variable `JetBrains Mono` (`400–700` weights, bundled `.woff2`) with `"SFMono-Regular", ui-monospace, Menlo, Consolas, "Liberation Mono", monospace`. Global `font-variant-numeric: tabular-nums` is enabled on `body` and `.mono` so counters, PIDs, uptimes, and timestamps never jitter during live updates.

### Hierarchy
- **Display** (`800`, `clamp(38px, 4.4vw, 60px)`, `1.04` line height, `-0.03em` tracking): Onboarding hero headline in `SetupView.vue` (and `54px` zero-state index numeral in `DashboardView.vue`).
- **Oversized Metric** (`800`, `46px` desktop / `38px` below `760px`, `1.0` line height, `-0.03em` tracking, tabular numerals): Dashboard active tunnel count (`运行中通道`) paired with `16px` `600`-weight suffix copy.
- **Headline** (`800`, `26px`, `1.15` line height, `-0.025em` tracking): Primary `.page-title` headers and `23px` telemetry column figures (`.band-val`).
- **Title** (`800`, `15px` `.section-title` / `16px` `.ledger-heading` / `18px` `.inspector-name`, `-0.01em` to `-0.015em` tracking): Ledger bars, inspector headings, and card titles.
- **Body** (`400`, `14px`, `1.5` line height): Default interface copy, dialog descriptions, and form controls; `13px–13.5px` for page subtitles and primary buttons.
- **Label** (`700`, `12.5px`, `1.4` line height): Form field labels and inspector keys; compact metadata, stamps, and filter tabs sit at `12px` (or `11px–11.5px` uppercase mono tags like `AUTO`, protocol chips, and `11px` obi brand subline).
- **Monospace** (`400–700`, `12px` in logs, routes, code blocks, and counters; `12.5px` in technical inputs and command textareas, `1.65` line height): Server endpoints, `npc://` launch commands, PIDs, durations, and log streams.

## Layout
The application shell is a full-height vertical flex frame (`100vh`) with zero left sidebar: the `64px` Vermilion Obi Command Band sits pinned at the top, and `<main>` owns scrolling beneath it. Shared pages center inside `max-width: 1560px` (`--content-max`) with `26px 32px 48px` desktop padding (`18px 16px 28px` at `<= 760px`). Settings caps at `1180px` with a sticky top anchor bar.

- **Obi Command Band Reflow:** Full desktop (`> 1120px`) displays brand mark + version subtitle, horizontal 4-view navigation (`总览` / `连接` / `日志` / `设置`) with live counts, active/error pulse strip, theme switcher, shortcuts button, and obsidian `导入命令` CTA. At `<= 1120px`, the subtitle and pulse strip hide. At `<= 860px`, padding tightens to `14px` and nav counts and theme text labels hide. At `<= 560px`, the top bar compacts to `54px` and `.obi-nav` detaches into a fixed 4-column obsidian bottom tab bar (`min-height: 54px`, `2px solid var(--obi-bg)` top border, `62px` bottom clearance on `<main>`).
- **Dashboard Split Ledger:** Above the workspace sits a full-bleed `--bg-soft` headline telemetry band (`22px 32px 20px` padding, `2px solid var(--border-strong)` bottom border) arranged in 4 columns (`minmax(260px, 1.3fr) minmax(180px, 1fr) minmax(170px, 0.9fr) auto`), collapsing to 2 columns at `<= 1140px` and 1 column at `<= 760px`. Below sits the ruled split workspace (`minmax(0, 1fr) 380px`) combining the tunnel route ledger and recent alerts on the left with the selected-tunnel inspector and live 5-line log tail on the right; it stacks vertically at `<= 1140px`.
- **View-Specific Splits & Breakpoints:** Profiles uses a `318px minmax(0, 1fr)` list-and-editor split (`270px` at `<= 1100px`, stacked at `<= 860px`); first-profile empty states pair a `248px–260px` obsidian index column with the command importer (hiding the index column at `<= 860px` / `<= 760px`). Logs switches its source rail to a wrapped horizontal strip at `<= 1000px` and wraps the console toolbar at `<= 530px`. Setup uses a two-column split (`minmax(380px, 1.02fr) minmax(520px, 0.98fr)`) that stacks at `<= 1040px`. Shared `.field-grid` collapses from 2 columns to 1 at `<= 900px`; `ImportReview` hides source-key and arrow columns at `<= 680px`.
- **Spacing Rhythm:** `6px` tight gaps (labels, filter strips, row actions), `10px` inline rows, `14px–16px` section stacks and form grids, `18px–20px` panel and inspector insets, and `32px` desktop page gutters.

## Elevation & Depth
Working surfaces are strictly flat and ink-ruled (`--shadow-sm: none`). Hierarchy comes from surface value steps (`--bg` -> `--bg-soft` -> `--surface` -> `--surface-2`), `1.5px–2px` border weights, and solid obsidian row spotlighting rather than lifted cards. Elevation shadows are reserved exclusively for floating menus, modal dialogs, and toast notifications.

### Shadow Vocabulary
- **Flat Surface (`--shadow-sm: none`):** All inline panels, ledger rows, buttons, and telemetry strips.
- **Floating Popover (`--shadow-md`):** `0 12px 32px rgb(23 22 20 / 12%)` in light mode and `0 12px 32px rgb(0 0 0 / 28%)` in dark mode — dropdown menus such as the profile backup popover.
- **Overlay Surface (`--shadow-lg`):** `0 22px 64px rgb(23 22 20 / 24%)` in light mode and `0 22px 64px rgb(0 0 0 / 48%)` in dark mode — `ModalDialog` panels (above `--dialog-scrim`) and `ToastStack` alerts.
- **Focus & Dark Spotlight Rings:** `0 0 0 3px var(--accent-soft)` for active form control focus halos; `outline: 1.5px solid var(--selected-border)` (`#d8d1c4` warm chalk) over `--selected-bg` (`#262a33`) for selected ledger and list rows in dark mode.

**The Rule Before the Lift Rule.** Separate adjacent workspaces with 1.5px–2px structural borders and chalk/carbon tonal shifts; introduce shadows only when a surface floats over the canvas.

## Shapes
Every interactive container follows a sharp editorial radius scale (`3px–6px`) paired with crisp ink borders, giving the client the taut geometry of printed instrumentation rather than soft pill-heavy SaaS cards.

- **Corner Radius Scale:** `3px` (`--radius-sm`) on buttons, inputs, selects, textareas, status stamps, filter tabs, obi controls, alert boxes, and toggle tracks; `4px` (`--radius-md`) on panels, cards, the split ledger frame, code blocks, modals, and toasts; `6px` (`--radius-lg`) on inset panel footers (`UpdateCard`); `8px` (`--radius-xl`) exclusively on the `BrandMark` badge frame; `2px` on micro-chips (`.proto-chip`, `.auto-chip`, `.obi-count`, `.activity-level`, toggle thumb); and `1px` on `.proto-bar`.
- **Structural Borders:** `2px solid var(--border-strong)` anchors primary horizontal and frame seams (obi bottom border, `.page-header`, `.headline-band`, `.dashboard-workspace` outer frame and center divider, and `ModalDialog`). `1.5px` strokes frame controls, panels, status stamps, and ledger rows; `1px` hairlines divide internal lists and key-value rows.
- **Circular Exceptions:** Pure circles (`50%`) are restricted to functional status indicators—the `16px` ranked `.status-ring` (`2.5px` border + `6px` inner core), `8px` `.dot` / `.pulse-dot`, `7px` `.obi-alert-dot`, and `999px` `ProgressBar` tracks.

## Components
- **Obi Command Band & Bottom Tab Bar (`AppShell.vue`):** High-contrast top navigation strip anchoring the entire workspace. `64px` height (`54px` on `<= 560px`), `0 24px` padding, vermilion fill (`#b83211` light / `#b83515` dark), `2px` obsidian bottom border. Active tabs invert to obsidian (`#171614` / `#121316`) with a `4px` saffron bottom bar (`#e5a01a` / `#f0b132`) and high-contrast white/chalk text; hover darkens with `rgb(23 22 20 / 16%)`; keyboard focus uses a `2px solid #fdfaf4` inset outline (`-3px` offset). On `<= 560px`, navigation moves to a fixed 4-column obsidian bottom bar where the active tab turns vermilion with a `3px` saffron underline.
- **Buttons (`base.css`):** Crisp rectilinear actions (`min-height: 36px`, `0 14px` padding, `3px` radius, `1.5px` border, `13.5px` `700`-weight). Variants: Primary (`--accent-btn` vermilion fill, white text), Secondary (`--surface` fill, `--border-strong` border), Ink (`--ink` obsidian fill, `--ink-on` text for high-contrast secondary CTAs like `新建连接` and obi `导入命令`), Ghost (transparent until hover), and Danger (`--error-soft` fill and `--error` border, inverting to solid `--error` on hover). Sizes include `.btn-sm` (`30px`, `0 10px`, `12px`), `.btn-lg` (`42px`, `0 18px`, `14px`), and `.btn-icon` (`34px` square). Active presses shift `translateY(1px)`; disabled reduces to `42%` opacity; focus uses `2px solid var(--accent)`.
- **Inputs, Selects & Search (`base.css`):** Tactile ink-ruled form controls (`min-height: 38px`, `8px 11px` padding, `1.5px solid var(--border)`, `3px` radius, `#ffffff` light / `#18191e` dark). Hover darkens border to `--border-strong`; focus switches border to `--accent` with a `0 0 0 3px var(--accent-soft)` halo; invalid states (`[aria-invalid="true"]` or `.has-error`) switch to `--error`. Technical inputs apply `.mono` (`12.5px` JetBrains Mono); selects use an embedded chevron SVG themed for light (`#171614`) and dark (`#f3eee4`).
- **Status Stamps & Ranked Status Rings (`StatusBadge.vue`, `base.css`):** Editorial rectangular stamps (`24px` height, `22px` compact, `0 8px` padding, `3px` radius, `1.5px` border, `12px` `800`-weight) replacing rounded pills. Paired in ledger rows with `16px` `.status-ring` emblems (`2.5px` outer ring + `6px` inner core dot) whose stroke and core fill shift together for `online` (`--ok`), `pending` (`--warn`), `error` (`--error`), `stopping` (`--info`), and hollow `idle` (`--text-4` outer ring only).
- **Protocol Color Bars (`base.css`, `ProfileCard.vue`):** Compact `.proto-chip` badges (`2px 7px` padding, `2px` radius, `1px solid var(--border-strong)`, `--bg-soft` fill, `11px` `700`-weight mono) leading with a `10px × 6px` `.proto-bar` color swatch (`1px` radius) keyed to TLS, QUIC, WSS/WS, KCP, TCP/HTTP, or Auto.
- **Signature: Ruled Tunnel Route Row (`ProfileCard.vue`):** Full-width ledger row (`15px 18px` padding, `1.5px solid var(--border)` bottom rule, zero corner radius) arranged in a 5-column grid (`22px` ranked ring, keyboard-focusable identity title + `自启` chip + `PID` / uptime meta, explicit mono route `[bar PROTO] ──▶ server`, compact status stamp, and inline `30px` `.mini-btn` log/start/stop controls). Hover tints to `--surface-hover`; runtime errors tint to `--error-soft` and append an inline `.row-diagnostic` strip with recovery hint and `查看错误日志` jump link; selecting a row spotlights it in solid obsidian (`#171614` light with bright status rings/chips/diagnostics) or `--selected-bg` (`#262a33`) with an inset `1.5px` warm-chalk outline in dark mode. Below `960px`, the route and actions wrap cleanly beneath identity.
- **Panels, Update Card & Modals (`base.css`, `UpdateCard.vue`, `ModalDialog.vue`, `ToastStack.vue`):** Panels use `--surface`, `1.5px solid var(--border)`, `4px` radius, and `20px` padding (`--shadow-sm: none`). `UpdateCard` pairs a `38px` ink-bordered status emblem (`3px` radius) with flush inset state footers (`--bg-soft` or `--ok-soft` / `--error-soft`). `ModalDialog` uses a `2px solid var(--border-strong)` frame, `4px` radius, `--bg-soft` header, `--surface-2` footer, and `--shadow-lg` over `--dialog-scrim`. `ToastStack` renders `1.5px`-bordered `4px`-radius alerts with `--shadow-lg` in the bottom-right corner.
- **Signature: Source-to-Profile Import Review (`ImportReview.vue`):** Four-column ruled mapping rows (`clamp(100px, 20%, 150px) 16px 88px minmax(0, 1fr)`, `10px` gap, `9px 0` padding, `1px solid var(--border-soft)` top border) pairing each parsed source key (`name`, `server`, `type`, `vkey`, `subprotocol`, `admit_key`) with an arrow, Chinese label, and editable control. Secrets default to masked password inputs with inline reveal toggles; at `<= 680px`, source keys and arrows hide while destination labels and inputs stay paired.

## Do's and Don'ts
### Do:
- **Do** keep the `64px` full-bleed Vermilion Obi Command Band (`#b83211` light / `#b83515` dark) pinned at the top on desktop and dock navigation to the 4-tab obsidian bottom bar below `560px`.
- **Do** use self-hosted `Archivo` (`500–800`) for display numerals, headlines, and UI text, and `JetBrains Mono` (`400–700`) with `tabular-nums` for endpoints, PIDs, launch commands, and log output.
- **Do** preserve light (`#f1f1ef` chalk ground / `#171614` ink) and dark (`#121316` carbon ground / `#f3eee4` ink) parity, ensuring `>= 4.5:1` contrast on both obi controls and spotlighted route rows.
- **Do** separate panels, telemetry strips, and ledger rows with `1.5px–2px` borders and flat tonal steps (`--shadow-sm: none`), reserving `--shadow-md` and `--shadow-lg` strictly for popovers, modals, and toasts.
- **Do** keep sharp editorial radii (`3px` controls/stamps, `4px` panels/modals, `2px` micro-chips) and pair every semantic color with text labels and ranked ring/dot geometry.
- **Do** preserve the explicit local-to-remote route line (`本机 npc ── [bar PROTO] ──▶ target`), industrial protocol color bars, and masked credential controls in `ImportReview.vue`.

### Don't:
- **Don't** reintroduce a desktop left navigation sidebar, muted violet accent palette, or boxed KPI stat cards in place of the top obi command band and ruled headline telemetry strip.
- **Don't** round buttons, status stamps, or filter chips into pill shapes (`999px` is reserved for `ProgressBar` tracks; circles are reserved for functional status rings and dots).
- **Don't** add ambient drop shadows, glassmorphic blurs, or decorative gradients to working panels, ledger rows, or buttons (keep brand assets aligned with the Vermilion Obi, Obsidian Ink, Warm Chalk, and Saffron palette in `BrandMark.vue` and `design/`).
- **Don't** drop self-hosted `Archivo` and `JetBrains Mono` for bare system display faces, or disable `tabular-nums` on live counters, PIDs, and timestamps.
- **Don't** signal online, reconnecting, or error states with color alone or hide recovery hints behind hover-only tooltips.
- **Don't** put real `vkey` values, credentials, or user-specific server addresses into documentation, sample rows, or component snippets.

---

**Authoritative source files:** [fonts.css](frontend/src/styles/fonts.css), [tokens.css](frontend/src/styles/tokens.css), [base.css](frontend/src/styles/base.css), [AppShell.vue](frontend/src/components/layout/AppShell.vue), [DashboardView.vue](frontend/src/views/DashboardView.vue), [ProfileCard.vue](frontend/src/components/profiles/ProfileCard.vue), [StatusBadge.vue](frontend/src/components/ui/StatusBadge.vue), [SetupView.vue](frontend/src/views/SetupView.vue), [UpdateCard.vue](frontend/src/components/update/UpdateCard.vue), [ImportReview.vue](frontend/src/components/profiles/ImportReview.vue), and [ModalDialog.vue](frontend/src/components/ui/ModalDialog.vue).
