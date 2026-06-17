package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// layout recomputes widget sizes for the current terminal dimensions.
func (m *model) layout() {
	if m.width < 20 || m.height < 10 {
		return
	}
	// Vertical budget:
	//   title (1) + url row (1) + gap (1) + panes + footer (2)
	contentH := m.height - 5
	if contentH < 6 {
		contentH = 6
	}

	// Left builder column ~45%, response pane the rest. Panes have borders (+2 each dim).
	leftW := m.width * 45 / 100
	if leftW < 24 {
		leftW = 24
	}
	rightW := m.width - leftW - 1
	if rightW < 20 {
		rightW = 20
	}

	innerLeftW := leftW - 2 // border
	if innerLeftW < 10 {
		innerLeftW = 10
	}

	// URL input width: full width minus method chip and labels.
	m.url.Width = m.width - lipgloss.Width(m.methodSegment()) - 10
	if m.url.Width < 10 {
		m.url.Width = 10
	}

	// Split the left column between headers (40%) and body (60%).
	paneInnerH := contentH - 4 // two pane titles + two borders worth
	if paneInnerH < 4 {
		paneInnerH = 4
	}
	hH := paneInnerH * 40 / 100
	if hH < 2 {
		hH = 2
	}
	bH := paneInnerH - hH
	if bH < 2 {
		bH = 2
	}

	m.headers.SetWidth(innerLeftW)
	m.headers.SetHeight(hH)
	m.body.SetWidth(innerLeftW)
	m.body.SetHeight(bH)

	m.resp.Width = rightW - 2
	m.resp.Height = contentH - 2
	if m.resp.Height < 2 {
		m.resp.Height = 2
	}
}

// methodSegment renders the "Method ◂ GET ▸" selector. The arrows are always
// present (so the URL field never shifts) but only light up when focused,
// making it clear the verb is changeable.
func (m model) methodSegment() string {
	mth := methods[m.methodIdx]
	focused := m.focus == fMethod

	labelSt := labelStyle
	arrowSt := dimStyle
	if focused {
		labelSt = labelFocusStyle
		arrowSt = labelFocusStyle
	}

	chipSt := methodStyle.Background(methodColor(mth))
	if focused {
		chipSt = chipSt.Reverse(true) // invert to pop while keeping the verb color
	}

	return lipgloss.JoinHorizontal(
		lipgloss.Center,
		labelSt.Render("Method"), " ",
		arrowSt.Render("◂"), " ",
		chipSt.Render(mth), " ",
		arrowSt.Render("▸"),
	)
}

// refreshResponseView updates the viewport content from the current response
// (or the generated command when in showCmd mode).
func (m *model) refreshResponseView() {
	if m.showCmd {
		cmd := m.currentRequest().commandString()
		m.resp.SetContent(wrap(cmd, m.resp.Width))
		m.resp.GotoTop()
		return
	}
	if !m.hasResp {
		m.resp.SetContent(dimStyle.Render("No response yet.\n\nBuild a request on the left and press Ctrl+R to send."))
		return
	}
	m.resp.SetContent(renderResponse(m.resp0, m.resp.Width))
	m.resp.GotoTop()
}

func renderResponse(r response, width int) string {
	var b strings.Builder

	if r.status != "" {
		st := statusOKStyle
		switch statusKindForCode(r.statusCode) {
		case stBad:
			st = statusBadStyle
		case stWarn, stInfo:
			st = statusWarnStyle
		}
		b.WriteString(st.Render(r.status))
		b.WriteString("  ")
		b.WriteString(dimStyle.Render(fmt.Sprintf("%s · %d bytes", r.elapsed.Round(1e6), len(r.rawBody))))
		b.WriteString("\n\n")
	}

	if r.headers != "" {
		b.WriteString(labelStyle.Render("── Headers ──"))
		b.WriteString("\n")
		b.WriteString(dimStyle.Render(wrap(stripStatusLine(r.headers), width)))
		b.WriteString("\n\n")
	}

	if r.err != "" {
		b.WriteString(statusBadStyle.Render("── curl stderr ──"))
		b.WriteString("\n")
		b.WriteString(statusBadStyle.Render(wrap(r.err, width)))
		b.WriteString("\n\n")
	}

	if r.body != "" {
		b.WriteString(labelStyle.Render("── Body ──"))
		b.WriteString("\n")
		b.WriteString(infoStyle.Render(wrap(r.body, width)))
	} else if r.err == "" {
		b.WriteString(dimStyle.Render("(empty body)"))
	}

	return b.String()
}

// stripStatusLine removes the leading HTTP status line from a header block,
// since it's already shown above.
func stripStatusLine(headers string) string {
	if i := strings.IndexByte(headers, '\n'); i >= 0 {
		return strings.TrimLeft(headers[i+1:], "\n")
	}
	return headers
}

// wrap hard-wraps long lines to fit the given width (preserving existing newlines).
func wrap(s string, width int) string {
	if width < 4 {
		return s
	}
	var out strings.Builder
	for i, line := range strings.Split(s, "\n") {
		if i > 0 {
			out.WriteByte('\n')
		}
		for lipgloss.Width(line) > width {
			out.WriteString(line[:width])
			out.WriteByte('\n')
			line = line[width:]
		}
		out.WriteString(line)
	}
	return out.String()
}

func (m model) View() string {
	if !m.ready {
		return "Loading…"
	}

	title := titleStyle.Render("curlgui") + " " +
		dimStyle.Render("a terminal curl wrapper")

	// URL row: method chip + URL input.
	urlLabel := labelStyle.Render("URL")
	if m.focus == fURL {
		urlLabel = labelFocusStyle.Render("URL")
	}
	urlRow := lipgloss.JoinHorizontal(
		lipgloss.Center,
		m.methodSegment(), "   ",
		urlLabel, " ",
		m.url.View(),
	)

	// Left builder column: headers + body panes.
	left := lipgloss.JoinVertical(
		lipgloss.Left,
		m.pane("Headers", m.headers.View(), m.focus == fHeaders),
		m.pane("Body", m.body.View(), m.focus == fBody),
	)

	// Right response pane.
	rightTitle := "Response"
	if m.showCmd {
		rightTitle = "curl command"
	}
	right := m.pane(rightTitle, m.resp.View(), m.focus == fResponse)

	body := lipgloss.JoinHorizontal(lipgloss.Top, left, " ", right)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		urlRow,
		body,
		m.footer(),
	)
}

// pane wraps content in a titled, optionally-focused border box.
func (m model) pane(title, content string, focused bool) string {
	st := paneStyle
	titleSt := labelStyle
	if focused {
		st = paneFocusStyle
		titleSt = labelFocusStyle
	}
	header := titleSt.Render(title)
	inner := lipgloss.JoinVertical(lipgloss.Left, header, content)
	return st.Render(inner)
}

func (m model) footer() string {
	keys := []struct{ k, d string }{
		{"Tab", "field"},
		{"Ctrl+R", "send"},
		{"Ctrl+Y", "copy curl"},
		{"Ctrl+G", "toggle cmd"},
		{"Ctrl+C", "quit"},
	}
	var parts []string
	for _, kv := range keys {
		parts = append(parts, keyStyle.Render(kv.k)+" "+dimStyle.Render(kv.d))
	}
	help := footerStyle.Render(strings.Join(parts, dimStyle.Render("  ·  ")))

	var statusSt lipgloss.Style
	switch m.statKnd {
	case stGood:
		statusSt = statusOKStyle
	case stBad:
		statusSt = statusBadStyle
	case stWarn:
		statusSt = statusWarnStyle
	default:
		statusSt = infoStyle
	}
	prefix := dimStyle.Render("▸ ")
	if m.sending {
		prefix = statusWarnStyle.Render("⟳ ")
	}
	status := prefix + statusSt.Render(truncate(m.status, m.width-2))

	return lipgloss.JoinVertical(lipgloss.Left, help, status)
}

func truncate(s string, w int) string {
	if w < 1 {
		return ""
	}
	if lipgloss.Width(s) <= w {
		return s
	}
	if w <= 1 {
		return "…"
	}
	return s[:w-1] + "…"
}
