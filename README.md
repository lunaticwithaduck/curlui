# curlgui

A terminal-based GUI (TUI) wrapper around `curl`, built with [Bubble Tea](https://github.com/charmbracelet/bubbletea).

Build requests interactively, fire them off, and read the response — without
memorizing curl flags. Everything still runs through real `curl` under the hood,
so behaviour matches what you'd get on the command line.

```
 POST  URL https://api.example.com/v1/things
╭── Headers ──────────────╮ ╭── Response ─────────────────╮
│ Content-Type: app/json  │ │ HTTP/2 200  120ms · 282 B   │
│ Authorization: Bearer … │ │ ── Headers ──               │
╰─────────────────────────╯ │ content-type: application…  │
╭── Body ─────────────────╮ │ ── Body ──                  │
│ {"name": "widget"}      │ │ { "id": 7, "name": … }      │
╰─────────────────────────╯ ╰─────────────────────────────╯
 Tab field · Ctrl+R send · Ctrl+Y copy curl · Ctrl+G toggle cmd · Ctrl+C quit
```

## Features

- **Request builder** — method (cycle with ←/→), URL, headers (one `Key: Value`
  per line), and a request body.
- **Response viewer** — status line, timing, size, response headers, and a body
  that's pretty-printed when it's JSON. Scrollable.
- **Copy / inspect the curl command** — `Ctrl+G` shows the exact, copy-pastable
  `curl` command for the current request; `Ctrl+Y` copies it to the clipboard.

## Requirements

- Go 1.21+ (to build)
- `curl` on your `PATH`
- For clipboard copy: one of `wl-copy`, `xclip`, `xsel`, or `pbcopy`

## Build & run

```sh
go build -o curlgui .
./curlgui
```

Or just `go run .`.

## Keybindings

| Key            | Action                                       |
| -------------- | -------------------------------------------- |
| `Tab` / `S-Tab`| Move between fields                          |
| `←` `→`        | Cycle HTTP method (when Method is focused)   |
| `Enter`        | Send (when URL is focused)                   |
| `Ctrl+R` / `F5`| Send the request                             |
| `Ctrl+Y`       | Copy the curl command to the clipboard       |
| `Ctrl+G`       | Toggle response ⟷ generated curl command     |
| `Ctrl+C`       | Quit                                         |

## Tests

```sh
go test ./...
```
