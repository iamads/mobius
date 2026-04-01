package chat

import "testing"

func TestSessionPreservesAppendOrder(t *testing.T) {
	session := NewSession()
	session.Append(Message{Role: RoleUser, Content: "first"})
	session.Append(Message{Role: RoleAssistant, Content: "second"})
	session.Append(Message{Role: RoleTool, Content: "third", Name: "bash"})

	messages := session.Messages()
	if len(messages) != 3 {
		t.Fatalf("expected 3 messages, got %d", len(messages))
	}

	if messages[0].Content != "first" || messages[0].Role != RoleUser {
		t.Fatalf("unexpected first message: %#v", messages[0])
	}

	if messages[2].Name != "bash" || messages[2].Role != RoleTool {
		t.Fatalf("unexpected third message: %#v", messages[2])
	}
}
