package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Focusable fields, in tab order.
const (
	fMethod = iota
	fURL
	fHeaders
	fBody
	fResponse
	fieldCount
)

var methods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}

type respMsg response

// statusKind controls how the footer status message is styled.
type statusKind int

const (
	stInfo statusKind = iota
	stGood
	stBad
	stWarn
)

type model struct {
	width, height int

	focus     int
	methodIdx int

	url     textinput.Model
	headers textarea.Model
	body    textarea.Model
	resp    viewport.Model

	hasResp bool
	resp0   response
	showCmd bool // response pane shows the generated curl command instead

	sending bool
	status  string
	statKnd statusKind

	ready bool
}

func initialModel() model {
	url := textinput.New()
	url.Placeholder = "https://api.example.com/v1/resource"
	url.Prompt = ""
	url.CharLimit = 0

	headers := textarea.New()
	headers.Placeholder = "Content-Type: application/json\nAuthorization: Bearer ..."
	headers.Prompt = ""
	headers.ShowLineNumbers = false
	headers.CharLimit = 0

	body := textarea.New()
	body.Placeholder = `{"key": "value"}`
	body.Prompt = ""
	body.ShowLineNumbers = false
	body.CharLimit = 0

	vp := viewport.New(0, 0)

	m := model{
		focus:     fURL,
		methodIdx: 0,
		url:       url,
		headers:   headers,
		body:      body,
		resp:      vp,
		status:    "Ready. Tab to move between fields, Ctrl+R to send.",
		statKnd:   stInfo,
	}
	m.url.Focus()
	return m
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) currentRequest() request {
	var hs []string
	for _, ln := range strings.Split(m.headers.Value(), "\n") {
		if strings.TrimSpace(ln) != "" {
			hs = append(hs, ln)
		}
	}
	return request{
		method:  methods[m.methodIdx],
		url:     strings.TrimSpace(m.url.Value()),
		headers: hs,
		body:    m.body.Value(),
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.layout()
		m.ready = true
		m.refreshResponseView()
		return m, nil

	case respMsg:
		m.sending = false
		m.hasResp = true
		m.resp0 = response(msg)
		m.showCmd = false
		m.refreshResponseView()
		if m.resp0.err != "" && m.resp0.status == "" {
			m.setStatus("Request failed: "+firstLine(m.resp0.err), stBad)
		} else {
			m.setStatus(fmt.Sprintf("%s — %s", m.resp0.status, m.resp0.elapsed.Round(time.Millisecond)), statusKindForCode(m.resp0.statusCode))
		}
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit

		case "tab":
			m.nextFocus(1)
			return m, textinput.Blink

		case "shift+tab":
			m.nextFocus(-1)
			return m, textinput.Blink

		case "ctrl+r", "f5":
			if m.sending {
				return m, nil
			}
			req := m.currentRequest()
			if req.url == "" {
				m.setStatus("Enter a URL first.", stWarn)
				return m, nil
			}
			m.sending = true
			m.setStatus("Sending "+req.method+" "+req.url+" …", stInfo)
			return m, sendRequest(req)

		case "ctrl+y":
			cmdStr := m.currentRequest().commandString()
			tool, err := copyToClipboard(cmdStr)
			if err != nil {
				m.setStatus("Copy failed: "+err.Error(), stBad)
			} else {
				m.setStatus("Copied curl command to clipboard ("+tool+").", stGood)
			}
			return m, nil

		case "ctrl+g":
			m.showCmd = !m.showCmd
			m.refreshResponseView()
			if m.showCmd {
				m.setStatus("Showing generated curl command. Ctrl+G to toggle, Ctrl+Y to copy.", stInfo)
			} else {
				m.setStatus("Showing response.", stInfo)
			}
			return m, nil
		}

		// Method selector: arrows cycle the verb.
		if m.focus == fMethod {
			switch msg.String() {
			case "left", "up", "h", "k":
				m.methodIdx = (m.methodIdx - 1 + len(methods)) % len(methods)
				return m, nil
			case "right", "down", "l", "j", " ", "enter":
				m.methodIdx = (m.methodIdx + 1) % len(methods)
				return m, nil
			}
			return m, nil
		}

		// Enter on the URL field sends the request.
		if m.focus == fURL && msg.String() == "enter" {
			req := m.currentRequest()
			if req.url == "" {
				m.setStatus("Enter a URL first.", stWarn)
				return m, nil
			}
			m.sending = true
			m.setStatus("Sending "+req.method+" "+req.url+" …", stInfo)
			return m, sendRequest(req)
		}
	}

	// Delegate to the focused component.
	var cmd tea.Cmd
	switch m.focus {
	case fURL:
		m.url, cmd = m.url.Update(msg)
	case fHeaders:
		m.headers, cmd = m.headers.Update(msg)
	case fBody:
		m.body, cmd = m.body.Update(msg)
	case fResponse:
		m.resp, cmd = m.resp.Update(msg)
	}
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m *model) nextFocus(dir int) {
	m.url.Blur()
	m.headers.Blur()
	m.body.Blur()

	m.focus = (m.focus + dir + fieldCount) % fieldCount
	switch m.focus {
	case fMethod:
		m.setStatus("Method field — press ←/→ to change the HTTP verb.", stInfo)
	case fURL:
		m.url.Focus()
	case fHeaders:
		m.headers.Focus()
	case fBody:
		m.body.Focus()
	}
}

func (m *model) setStatus(s string, k statusKind) {
	m.status = s
	m.statKnd = k
}

// sendRequest runs curl off the UI thread and returns the parsed response.
func sendRequest(req request) tea.Cmd {
	return func() tea.Msg {
		return respMsg(req.run())
	}
}

func statusKindForCode(code int) statusKind {
	switch {
	case code >= 200 && code < 300:
		return stGood
	case code >= 300 && code < 400:
		return stInfo
	case code >= 400:
		return stBad
	default:
		return stWarn
	}
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// Ensure lipgloss is referenced even if View moves to another file.
var _ = lipgloss.JoinVertical
