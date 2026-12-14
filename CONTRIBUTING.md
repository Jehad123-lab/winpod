# Contributing to WinPod

Thanks for helping! WinPod is a small Go project; the MCP/OAuth/Funnel
core is ported from [DroidPod](https://github.com/HyunSeob/droidpod)'s
`tsfunnel`, with a Win32 backend in `backend_windows.go`.

## Build

Requires Go (see `go.mod`). Cross-compile from any OS:

```bash
GOOS=windows GOARCH=amd64 go build -o winpod.exe .
```

## Test

```bash
go vet ./...
GOOS=windows go vet ./...
go test ./...
```

## Guidelines

- Keep it a single exe, no install, no admin.
- Security-sensitive changes (pairing, scopes, capture) need tests and a
  clear explanation of the threat model.
- Issues: include WinPod version, Windows version/build, and what the
  console printed (never post your pairing code or tokens).
- Response time: issues are usually answered within a few days.

Good first issues are labelled
[`good first issue`](https://github.com/shifatmasud/winpod/labels/good%20first%20issue).
