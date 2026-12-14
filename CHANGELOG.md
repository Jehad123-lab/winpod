# Changelog

## v0.1.0 — 2026-12-13

First public release.

- Single `winpod.exe` (no install, no admin) embedding Tailscale Funnel.
- MCP (Streamable HTTP) server with OAuth device-flow pairing; 6-digit
  console pairing code, rotating every run and after each pairing.
- Tools: `pc_status`, `pc_screenshot`, `pc_list_windows`, `pc_wait`,
  `pc_click`, `pc_type`, `pc_key`, `pc_scroll`, `pc_open_app`,
  `pc_open_url`.
- `pc:read` / `pc:control` scopes enforced server-side.
- Console excluded from screen capture (`WDA_EXCLUDEFROMCAPTURE`) so the
  pairing code cannot leak via screenshot — fix for an issue caught in
  review by HyunSeob (DroidPod maintainer).
- Verified live on an ASUS E410, Windows 10 Home (build 19045).
