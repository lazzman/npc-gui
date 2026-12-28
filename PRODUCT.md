# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Developers and operators who keep NPS reverse-tunnel connections running over long periods. They need to configure or import connection profiles, check whether each tunnel is healthy, and act on failures without losing access to logs or process controls.

## Product Purpose

NPC GUI is a Wails desktop client for managing `npc` reverse-tunnel processes. It brings profile configuration, process control, runtime state, logs, and client maintenance into one local application. Success means users can establish and maintain the intended connections while quickly understanding and recovering from failures.

## Positioning

Each connection profile owns its configuration, an isolated `npc` process, state, and logs, so one desktop client can manage multiple independent NPS connections without conflating their runtime data.

## Operating Context

Users work in a desktop environment while one or more reverse tunnels run for long periods. They commonly paste or import an NPS launch command, configure a profile, start or stop its process, inspect live status and logs, and maintain the `npc` binary.

## Capabilities and Constraints

- Profiles support automatic transport negotiation, TCP, TLS, KCP, QUIC, WS, WSS, HTTP, HTTPS, proxy, authentication, and reconnect settings.
- Launch-command import reviews supported profile fields from both legacy flag commands and newer `npc://` links, without running npc or Docker.
- Newer launch links can retain their path, WebSocket subprotocol, and admission key in local profile configuration; compatible npc versions are required to use link types they understand.
- Users can control one isolated `npc` process per profile, inspect runtime state, filter/search/follow logs, and export logs.
- The client can detect, download, verify, and update the `npc` binary from GitHub Releases.
- System integration includes the tray, launch at login, desktop notifications, and close-to-tray behavior.
- Appearance supports follow-system, light, and dark modes; follow-system responds to operating-system appearance changes.
- `npc` is an independently obtained NPS client binary and is not bundled as the application’s GPLv3 core.
- Keep real vkey values, credentials, and user-specific server addresses out of source and documentation.

## Brand Commitments

Preserve the NPC GUI product name and existing NPC logo assets unless the user asks to change them. The interface uses Simplified Chinese today.

## Evidence on Hand

The repository includes the running Vue/Wails interface, `docs/screenshots/` captures, `design/appicon.png`, and `frontend/public/logo-mark.svg`. Do not invent customer, performance, or deployment claims.

## Product Principles

- Make connection setup and launch-command import the quickest path into the product.
- Keep each profile’s configuration, process, state, and logs understandable as one unit.
- Make connection health and recovery actions easy to find while tunnels run.
- Preserve existing capabilities when reorganizing the interface.
