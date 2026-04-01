package confirm

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

type PromptResolver struct {
	Reader *bufio.Reader
	Writer io.Writer
}

func (p PromptResolver) Approve(request Request) bool {
	if p.Reader == nil || p.Writer == nil {
		return false
	}

	_, _ = fmt.Fprintf(p.Writer, "\nApprove tool %q with args %v? [y/N]: ", request.ToolCall.Name, request.ToolCall.Arguments)
	line, err := p.Reader.ReadString('\n')
	if err != nil {
		return false
	}

	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes"
}
