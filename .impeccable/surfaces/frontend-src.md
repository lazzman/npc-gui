---
version: 1
slug: "frontend-src"
primary_target: "frontend/src"
related_targets: ["frontend/src/views/DashboardView.vue","frontend/src/components/layout/AppShell.vue","frontend/src/views/TrayPanelView.vue"]
---

# NPC GUI workspace

Mode: Operate. Scope: main window, connection profiles, logs, setup, settings, and the desktop tray on macOS, Windows, and Linux. Preserve existing profile configuration, process ownership, local import, and appearance preferences.

## Direction contract

**THESIS:** Keep the connection list and its live details in view together, rather than asking users to navigate away to learn why a tunnel failed.

**OWN-WORLD:** Native desktop graphite: cool pale gray shell, white or charcoal panels, fine rules, restrained rounded corners, and monochrome switches. Keep NPC branding and reserve color for operational states.

**STORY:** Find a connection, switch its process on or off, and read its latest logs without leaving the list. The same row grammar carries into the tray for quick control with the main window closed.

**FIRST VIEWPORT:** At 1440×900, a 222px side rail holds navigation and state filters. A compact search header sits above a full-width connection list. Rows start collapsed; opening one reveals its runtime, settings, and recent logs directly underneath. The tray opens separately with four state filters, compact rows, batch actions, launch-at-login, and quit.

**FORM:** “清单和详情,” a Magpie-inspired workspace with one expanded connection at a time. The details share the list’s width and scroll position instead of occupying a permanent right pane.

**FINISH:** unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance
