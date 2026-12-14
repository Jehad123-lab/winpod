# Security Policy

WinPod gives a paired AI agent the ability to see and drive a Windows PC,
so security reports are taken seriously.

## Reporting a vulnerability

Please report privately via GitHub: **Security → Report a vulnerability**
on this repository. Do not open a public issue for security problems.

Include: WinPod version, Windows version, what an attacker/agent can do,
and steps to reproduce. You should get a response within a few days.

## Security model (summary)

- MCP endpoint over Tailscale Funnel; every request requires an OAuth token.
- Pairing requires a 6-digit code displayed only in the WinPod console on
  the PC; codes rotate every run and after every pairing.
- Tokens stored hashed in `%APPDATA%\WinPod`.
- `pc:read` / `pc:control` scopes enforced server-side.
- Console window excluded from screen capture
  (`WDA_EXCLUDEFROMCAPTURE`) so the pairing code cannot be screenshotted;
  if exclusion is unavailable (for example under a ConPTY terminal),
  capture/input are refused while the console is visible.
- Locked screens and UAC prompts cannot be driven.

Only the latest release is supported with security fixes.
