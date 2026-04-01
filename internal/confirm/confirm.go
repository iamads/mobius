package confirm

import "mobius/internal/tools"

type Request struct {
	ToolCall tools.Call
}

type Resolver interface {
	Approve(Request) bool
}
