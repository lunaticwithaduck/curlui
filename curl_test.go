package main

import (
	"strings"
	"testing"
)

func TestArgsAndCommand(t *testing.T) {
	r := request{
		method:  "POST",
		url:     "https://api.example.com/x",
		headers: []string{"Content-Type: application/json", "  ", "X-A: b"},
		body:    `{"a":1}`,
	}
	got := r.commandString()
	for _, want := range []string{"-X POST", "-H 'Content-Type: application/json'", "--data-raw", "https://api.example.com/x"} {
		if !strings.Contains(got, want) {
			t.Errorf("command missing %q\n  got: %s", want, got)
		}
	}
	if strings.Contains(got, "-H ''") {
		t.Errorf("blank header should be skipped: %s", got)
	}
}

func TestGetOmitsMethodFlag(t *testing.T) {
	r := request{method: "GET", url: "https://x.test"}
	if strings.Contains(r.commandString(), "-X") {
		t.Errorf("GET should not emit -X: %s", r.commandString())
	}
}

func TestSplitHeadersBody(t *testing.T) {
	out := "HTTP/1.1 301\r\nLocation: /y\r\n\r\nHTTP/1.1 200\r\nContent-Type: text/plain\r\n\r\nhello world"
	h, b := splitHeadersBody(out)
	if !strings.HasPrefix(h, "HTTP/1.1 200") {
		t.Errorf("expected last header block, got: %q", h)
	}
	if b != "hello world" {
		t.Errorf("body = %q", b)
	}
}

func TestParseStatusLine(t *testing.T) {
	s, c := parseStatusLine("HTTP/2 404 Not Found\ncontent-type: x")
	if c != 404 || !strings.HasPrefix(s, "HTTP/2 404") {
		t.Errorf("got status=%q code=%d", s, c)
	}
}

func TestPrettyJSON(t *testing.T) {
	got := prettyIfJSON(`{"a":1,"b":[2,3]}`)
	if !strings.Contains(got, "\n  \"a\": 1") {
		t.Errorf("not pretty-printed:\n%s", got)
	}
	if prettyIfJSON("plain text") != "plain text" {
		t.Error("non-JSON should be unchanged")
	}
}
