---
name: NPC GUI
description: A color-indexed technical workspace for reviewing and running NPS connections.
colors:
  primary: "#6b50b6"
  primary-strong: "#573c9e"
  secondary: "#61529c"
  neutral-bg: "#f5f3fa"
  neutral-surface: "#ffffff"
  neutral-ink: "#302942"
  neutral-muted: "#60546f"
  on-primary: "#ffffff"
  state-success: "#216548"
  state-warning: "#88550b"
  state-error: "#b0334b"
  state-info: "#2e64a1"
typography:
  display:
    fontFamily: "-apple-system, BlinkMacSystemFont, \"Segoe UI\", \"PingFang SC\", \"Hiragino Sans GB\", \"Microsoft YaHei\", \"Noto Sans SC\", sans-serif"
    fontSize: "clamp(38px, 4.4vw, 62px)"
    fontWeight: 760
    lineHeight: 1.04
    letterSpacing: "-0.055em"
  headline:
    fontFamily: "-apple-system, BlinkMacSystemFont, \"Segoe UI\", \"PingFang SC\", \"Hiragino Sans GB\", \"Microsoft YaHei\", \"Noto Sans SC\", sans-serif"
    fontSize: "26px"
    fontWeight: 650
    lineHeight: 1.2
    letterSpacing: "-0.025em"
  title:
    fontFamily: "-apple-system, BlinkMacSystemFont, \"Segoe UI\", \"PingFang SC\", \"Hiragino Sans GB\", \"Microsoft YaHei\", \"Noto Sans SC\", sans-serif"
    fontSize: "18px"
    fontWeight: 650
    letterSpacing: "-0.02em"
  body:
    fontFamily: "-apple-system, BlinkMacSystemFont, \"Segoe UI\", \"PingFang SC\", \"Hiragino Sans GB\", \"Microsoft YaHei\", \"Noto Sans SC\", sans-serif"
    fontSize: "14px"
    lineHeight: 1.5
  label:
    fontFamily: "-apple-system, BlinkMacSystemFont, \"Segoe UI\", \"PingFang SC\", \"Hiragino Sans GB\", \"Microsoft YaHei\", \"Noto Sans SC\", sans-serif"
    fontSize: "12.5px"
    fontWeight: 600
  mono:
    fontFamily: "\"SFMono-Regular\", ui-monospace, Menlo, Consolas, \"Liberation Mono\", monospace"
    fontSize: "12px"
    lineHeight: 1.65
rounded:
  sm: "6px"
  md: "8px"
  lg: "10px"
  pill: "999px"
components:
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.on-primary}"
    typography: "{typography.body}"
    rounded: "{rounded.sm}"
    height: "36px"
    padding: "0 13px"
  input:
    backgroundColor: "{colors.neutral-surface}"
    textColor: "{colors.neutral-ink}"
    typography: "{typography.body}"
    rounded: "{rounded.sm}"
    height: "38px"
    padding: "8px 11px"
  panel:
    backgroundColor: "{colors.neutral-surface}"
    textColor: "{colors.neutral-ink}"
    rounded: "{rounded.lg}"
    padding: "20px"
---

# Design System: NPC GUI

## Overview
**Creative North Star: ‘分色索引’ (Color-Indexed Workspace)**
“分色索引” (Color-Indexed Workspace) treats the working surface like a technical loose-leaf field index: muted violet marks current navigation and selected context, while a warm lilac ground keeps long sessions visually registered. The cue is organizational, not decorative: everyday desktop structure stays in charge, not literal paper or binder mechanics.
The app stays calm and exact. A system UI sans carries scanning and controls; thin borders, aligned field rows, and restrained tonal changes keep configuration legible. Monospace appears where commands, endpoints, or raw identifiers benefit from exact alignment. The signature moment is source-to-profile review, where parsed launch fields map visibly to editable profile fields.
Light and dark keep the same color roles across ambient conditions; system follows the operating system, while explicit light and dark choices remain available. Familiar controls and clear semantic state colors make the workspace practical rather than theatrical.
**Key Characteristics:**
- Muted violet navigation sits on a warm lilac work ground.
- Flat, line-defined surfaces keep connection data easy to scan.
- System UI sans keeps copy readable at 14px; compact metadata starts at 12px.
- Source-to-profile field mapping is the signature; decorative paper controls are not.

## Colors
The default light palette is warm lilac and muted violet; the dark counterpart shifts the same structural and status roles to deep plum surfaces and pale lavender accents. Frontmatter colors name the light base, while the shipped theme overrides preserve those roles in dark mode.

### Primary
- **Index Violet:** Use for active navigation, selected context, the primary action, and the keyboard-focus accent; softer and stronger companions tune emphasis without introducing decorative gradients.

### Secondary
- **Blue Violet:** A restrained supporting accent for secondary distinctions; keep it separate from success, warning, error, and information semantics.

### Semantic States
- **Connection green, caution amber, failure berry, and information blue:** Pair each state foreground with its matching soft surface and border tokens; the dark theme remaps all three for contrast.

### Neutral
- **Warm lilac ground, white work surfaces, plum-ink text, and quieter text levels:** Use tonal steps and thin outlines to separate the rail, page ground, controls, and work surfaces.

**The Index, Not the Artifact Rule.** Use regional color for wayfinding and selection; keep the loose-leaf idea in information organization, not literal paper mechanics or fake chrome.

## Typography
The workhorse family is the system UI stack with platform and Simplified Chinese fallbacks. Body copy is compact but readable; headings use the same family rather than a separate display face. The mono stack is reserved for technical strings, not ordinary prose.

### Hierarchy
- **Display** (760, 38–62px clamp, 1.04 line height, −0.055em tracking): the setup screen heading only.
- **Headline** (650, 26px, 1.2 line height, −0.025em tracking): regular page titles.
- **Title** (650, 18px, −0.02em tracking): task and section headings.
- **Body** (14px, 1.5 line height): default interface and explanatory copy.
- **Label** (12.5px, 600 weight); compact metadata sits at 12px. The dashboard plot labels now use the same 12px floor.
- **Monospace** (12px in code blocks; 12.5px in technical form values): command text, host values, identifiers, and raw protocol fields.

## Layout
The desktop shell pairs a 188px navigation rail with a flexible main region. At 760px and below, the rail becomes a horizontal top navigation; the main region owns its own scroll area. Shared pages cap at 1500px and use 30px top, 34px horizontal, and 52px bottom padding.

Use measured working rhythms rather than a universal grid: shared stacks use 16px gaps and inline rows commonly use 10px; the main page inset is 20px. The profile workspace gives the list 318px beside a flexible editor, reducing the list to 270px at 1100px and stacking the panes at 860px. First-profile setup pairs a 248px context rail with the command import and profile editor.

Responsive changes are task-specific: shared form grids collapse at 900px; import review hides its source-key and arrow columns at 680px; small command actions wrap at 480px. Preserve the field order and readable controls when these layouts reflow.

## Elevation & Depth
Working surfaces are primarily flat and line-defined. Cards and panels use a very subtle light shadow, 0 1px 2px rgb(52 35 85 / 3%); the strong light shadow, 0 22px 70px rgb(35 22 58 / 18%), is reserved for modal and toast overlays. Dark mode resolves the same two roles to black-tinted equivalents.

**The Line Before the Lift Rule.** Separate working areas with tonal value and one-pixel borders; reserve strong shadow for modal and toast overlays.

## Shapes
The recurring corner scale is 6px for controls, 8px for code and grouped content, and 10px for large panels. One-pixel borders carry most separation; status chips are the deliberate 999px pill exception. Keep the rest of the interface rectilinear and compact rather than rounding every surface into a card.

## Components
- **Buttons:** Short, role-coded actions use a 36px minimum height, 13px horizontal padding, a 1px border, and 6px corners. Primary buttons use the accent; secondary buttons use a raised neutral surface; ghost actions begin transparent; danger actions use the error tint. Hover shifts surface and border, primary hover deepens the accent, active presses down 1px, disabled controls reduce to 45% opacity, and keyboard focus uses a 2px accent outline.
- **Inputs:** Standard inputs and selects are 38px minimum height with 8px vertical and 11px horizontal padding, a 1px border, and 6px corners. Hover strengthens the border; focus uses the accent border and a 3px soft ring; errors switch to the error border. Textareas stay vertically resizable, and select controls keep their familiar affordance.
- **Navigation:** The 188px tinted rail stacks 44px navigation rows with 6px corners. A selected row uses the light active surface, a complete accent-border outline, and accent text. At 760px the same items move into the familiar horizontal top bar.
- **Status chips:** Compact 22px pills use 12px semibold labels, 8px horizontal padding, and a small dot where shown. Online is success; starting, running, and reconnecting are caution; errors are failure; stopping is information; stopped is muted. Text and dot remain present so meaning is not carried by hue alone.
- **Panels:** The shared panel surface uses a 1px neutral border, a 10px radius, a subtle shadow, and 20px padding where the padded variant is used. Let internal dividers and tonal shifts organize content before adding more lift.
- **Signature: Source-to-Profile Review:** The imported source key, arrow, editable field label, and standard input or select form one aligned row. On wide layouts the columns are source key, 16px arrow, 88px label, and flexible control, with 10px gaps and 9px vertical padding. On narrow layouts the source key and arrow disappear while the destination label and control remain paired; sensitive values remain in standard masked fields.

## Do's and Don'ts
### Do
- **Do** keep the muted violet accent on navigation, selection, primary actions, and keyboard focus.
- **Do** preserve the system, light, and dark role mapping and use the paired semantic status palettes.
- **Do** favor 14px body and 12px metadata; reserve monospace for commands, endpoints, identifiers, and code values.
- **Do** show imported source keys beside the editable profile fields they feed, with credentials in standard masked controls.
- **Do** keep familiar buttons, selects, inputs, and textareas; retain the 188px rail and 760px mobile shell switch.

### Don't
- **Don't** turn “分色索引” into literal binder tabs, paper textures, page stacks, or fake window chrome.
- **Don't** use a neon, glossy, or gradient-led dashboard treatment.
- **Don't** signal runtime state with purple alone or color alone; preserve readable labels and semantic state colors.
- **Don't** replace standard form controls with bespoke illustrated controls.

**Screenshot provenance:** [dashboard.png](docs/screenshots/dashboard.png), [logs.png](docs/screenshots/logs.png), [profiles.png](docs/screenshots/profiles.png), and [settings.png](docs/screenshots/settings.png) are repository-local 1500×810 PNG captures of the shipped views with illustrative sample profiles and example domains, not a live NPS account. They are supporting visual evidence, not external inspiration or token sources; the live CSS and components remain authoritative. No external image assets are part of this design system.

The current source of truth is [frontend/src/styles/tokens.css](frontend/src/styles/tokens.css), [frontend/src/styles/base.css](frontend/src/styles/base.css), [AppShell.vue](frontend/src/components/layout/AppShell.vue), and [ImportReview.vue](frontend/src/components/profiles/ImportReview.vue).
