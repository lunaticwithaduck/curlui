package main

import (
	"os/exec"
	"strings"
)

// clipboardTool finds an available clipboard utility and the args to copy via stdin.
func clipboardTool() (string, []string) {
	candidates := []struct {
		bin  string
		args []string
	}{
		{"wl-copy", nil},
		{"xclip", []string{"-selection", "clipboard"}},
		{"xsel", []string{"--clipboard", "--input"}},
		{"pbcopy", nil}, // macOS, harmless to probe
	}
	for _, c := range candidates {
		if _, err := exec.LookPath(c.bin); err == nil {
			return c.bin, c.args
		}
	}
	return "", nil
}

// copyToClipboard writes text to the system clipboard. Returns the tool name
// used, or an error string if no tool is available / it failed.
func copyToClipboard(text string) (string, error) {
	bin, args := clipboardTool()
	if bin == "" {
		return "", errNoClipboard
	}
	cmd := exec.Command(bin, args...)
	cmd.Stdin = strings.NewReader(text)
	if err := cmd.Run(); err != nil {
		return bin, err
	}
	return bin, nil
}

type clipErr string

func (e clipErr) Error() string { return string(e) }

const errNoClipboard = clipErr("no clipboard tool found (install wl-clipboard, xclip, or xsel)")
