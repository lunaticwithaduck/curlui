package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os/exec"
	"strings"
	"time"
)

// request holds everything needed to build a curl invocation.
type request struct {
	method  string
	url     string
	headers []string // each "Key: Value"
	body    string
}

// args returns the curl arguments for a "clean" command — the one a user would
// type themselves (no transport flags like -sS/-i). Used for display and copy.
func (r request) args() []string {
	var a []string
	// Emit -X for any non-GET verb, and also for GET-with-body so curl doesn't
	// silently promote it to POST.
	if r.method != "" && (r.method != "GET" || r.body != "") {
		a = append(a, "-X", r.method)
	}
	for _, h := range r.headers {
		h = strings.TrimSpace(h)
		if h == "" {
			continue
		}
		a = append(a, "-H", h)
	}
	if r.body != "" {
		a = append(a, "--data-raw", r.body)
	}
	a = append(a, r.url)
	return a
}

// commandString renders a copy-pastable, shell-quoted curl command.
func (r request) commandString() string {
	parts := []string{"curl"}
	for _, a := range r.args() {
		parts = append(parts, shellQuote(a))
	}
	return strings.Join(parts, " ")
}

// shellQuote single-quotes an argument if it contains anything that a POSIX
// shell would interpret.
func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	if !strings.ContainsAny(s, " \t\n\"'\\$`*?[](){}<>|&;~#!=") {
		return s
	}
	// Wrap in single quotes, escaping embedded single quotes.
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// response is the parsed result of running curl.
type response struct {
	status     string // e.g. "HTTP/2 200"
	statusCode int
	headers    string // raw response headers block
	body       string // response body (pretty-printed if JSON)
	rawBody    string // original body
	elapsed    time.Duration
	err        string // execution-level error (e.g. connection refused)
}

// run executes curl for the request and parses the response. It includes the
// transport flags (-sS to surface errors, -i to capture response headers).
func (r request) run() response {
	exec := append([]string{
		"-sS",                  // silent but show errors
		"-i",                   // include response headers in output
		"--max-time", "60",     // safety timeout
	}, r.args()...)

	ctx, cancel := context.WithTimeout(context.Background(), 65*time.Second)
	defer cancel()

	start := time.Now()
	cmd := commandContext(ctx, "curl", exec...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	elapsed := time.Since(start)

	resp := response{elapsed: elapsed}

	out := stdout.String()
	if strings.TrimSpace(out) == "" {
		// No HTTP output — surface the error from curl/stderr.
		msg := strings.TrimSpace(stderr.String())
		if msg == "" && runErr != nil {
			msg = runErr.Error()
		}
		if msg == "" {
			msg = "no response received"
		}
		resp.err = msg
		return resp
	}

	// curl -i emits the header block, then a blank line, then the body.
	// Redirects can produce multiple header blocks; keep the last one.
	headerPart, bodyPart := splitHeadersBody(out)
	resp.headers = strings.TrimRight(headerPart, "\r\n")
	resp.rawBody = bodyPart
	resp.body = prettyIfJSON(bodyPart)
	resp.status, resp.statusCode = parseStatusLine(headerPart)

	// Append any stderr (warnings) so they aren't lost.
	if e := strings.TrimSpace(stderr.String()); e != "" {
		resp.err = e
	}
	return resp
}

// splitHeadersBody splits curl -i output into the (last) header block and body.
func splitHeadersBody(out string) (headers, body string) {
	out = strings.ReplaceAll(out, "\r\n", "\n")
	for {
		idx := strings.Index(out, "\n\n")
		if idx < 0 {
			// No body separator found; treat all as headers.
			return out, ""
		}
		headers = out[:idx]
		body = out[idx+2:]
		// If the remaining body still starts with another HTTP status line
		// (a redirect chain), advance past it.
		if strings.HasPrefix(body, "HTTP/") {
			out = body
			continue
		}
		return headers, body
	}
}

// parseStatusLine extracts the status line and numeric code from a header block.
func parseStatusLine(headers string) (string, int) {
	headers = strings.ReplaceAll(headers, "\r\n", "\n")
	line := headers
	if i := strings.IndexByte(headers, '\n'); i >= 0 {
		line = headers[:i]
	}
	line = strings.TrimSpace(line)
	code := 0
	fields := strings.Fields(line)
	if len(fields) >= 2 {
		// e.g. "HTTP/2 200" or "HTTP/1.1 404 Not Found"
		for _, f := range fields[1:] {
			if n, ok := atoi3(f); ok {
				code = n
				break
			}
		}
	}
	return line, code
}

// atoi3 parses a 3-digit status code.
func atoi3(s string) (int, bool) {
	if len(s) != 3 {
		return 0, false
	}
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}

// prettyIfJSON pretty-prints the body when it parses as JSON; otherwise returns
// it unchanged.
func prettyIfJSON(body string) string {
	trimmed := strings.TrimSpace(body)
	if trimmed == "" {
		return body
	}
	if trimmed[0] != '{' && trimmed[0] != '[' {
		return body
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, []byte(trimmed), "", "  "); err != nil {
		return body
	}
	return buf.String()
}

// commandContext is a tiny indirection so the import stays tidy.
func commandContext(ctx context.Context, name string, arg ...string) *exec.Cmd {
	return exec.CommandContext(ctx, name, arg...)
}
