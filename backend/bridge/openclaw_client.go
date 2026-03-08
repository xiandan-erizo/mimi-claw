package bridge

import (
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// OpenClawClient encapsulates communication with OpenClaw.
// MVP: uses CLI `openclaw agent`. V2: can swap to Gateway WebSocket.
type OpenClawClient struct{}

// NewOpenClawClient creates a new client.
func NewOpenClawClient() *OpenClawClient {
	return &OpenClawClient{}
}

// SendToAgent sends a message to an OpenClaw agent and returns the reply text.
// This blocks until the agent responds.
func (c *OpenClawClient) SendToAgent(agentID, message string) (string, error) {
	cmd := exec.Command("openclaw", "agent", "--agent", agentID, "--message", message)

	var outBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &outBuf

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("openclaw agent failed: %w (output: %s)", err, outBuf.String())
	}

	return parseReply(outBuf.String()), nil
}

// stripANSI removes ANSI escape codes.
func stripANSI(s string) string {
	re := regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)
	return re.ReplaceAllString(s, "")
}

// parseReply extracts meaningful text from openclaw CLI output.
func parseReply(raw string) string {
	clean := stripANSI(raw)
	var lines []string

	for _, line := range strings.Split(clean, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		// Skip openclaw UI chrome
		if strings.HasPrefix(trimmed, "◇") || strings.HasPrefix(trimmed, "◆") ||
			strings.HasPrefix(trimmed, "┌") || strings.HasPrefix(trimmed, "│") ||
			strings.HasPrefix(trimmed, "└") || strings.HasPrefix(trimmed, "🦞") ||
			strings.HasPrefix(trimmed, "─") {
			continue
		}
		lines = append(lines, trimmed)
	}

	return strings.Join(lines, " ")
}
