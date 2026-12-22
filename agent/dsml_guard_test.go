package agent

import (
	"context"
	"iter"
	"strings"
	"testing"

	"github.com/Autumn-27/norma/llm"
)

const brokenTail = "Let me look at the 500 body.</｜DSML｜ parameter>\n</｜DSML｜ invoke>\n</｜DSML｜ calls>"

// sequenceProvider returns one scripted reply per call and records the requests.
type sequenceProvider struct {
	replies [][]llm.StreamEvent
	reqs    []llm.CompletionRequest
}

func (p *sequenceProvider) Stream(_ context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error] {
	return func(yield func(llm.StreamEvent, error) bool) {
		i := len(p.reqs)
		p.reqs = append(p.reqs, req)
		if i >= len(p.replies) {
			i = len(p.replies) - 1
		}
		for _, e := range p.replies[i] {
			if !yield(e, nil) {
				return
			}
		}
	}
}

func (p *sequenceProvider) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error) {
	var msg llm.Message
	msg.Role = llm.RoleAssistant
	var text strings.Builder
	for e := range p.Stream(ctx, req) {
		switch e.Type {
		case llm.SETextDelta:
			text.WriteString(e.Text)
		case llm.SEToolUseStart:
			msg.Content = append(msg.Content, llm.ContentBlock{Type: llm.BlockToolUse, ID: e.ToolID, Name: e.ToolName})
		}
	}
	if text.Len() > 0 {
		msg.Content = append([]llm.ContentBlock{llm.TextBlock(text.String())}, msg.Content...)
	}
	return msg, "end_turn", llm.Usage{}, nil
}

func textReply(parts ...string) []llm.StreamEvent {
	evs := []llm.StreamEvent{{Type: llm.SEMessageStart}}
	for _, p := range parts {
		evs = append(evs, llm.StreamEvent{Type: llm.SETextDelta, Text: p})
	}
	return append(evs, llm.StreamEvent{Type: llm.SEMessageDelta, StopReason: "end_turn"}, llm.StreamEvent{Type: llm.SEMessageStop})
}

func toolReply() []llm.StreamEvent {
	return []llm.StreamEvent{
		{Type: llm.SEMessageStart},
		{Type: llm.SETextDelta, Text: "Let me look."},
		{Type: llm.SEToolUseStart, ToolID: "c1", ToolName: "Bash"},
		{Type: llm.SEToolInputJSON, Text: `{"command":"true"}`},
		{Type: llm.SEMessageDelta, StopReason: "tool_use"},
		{Type: llm.SEMessageStop},
	}
}

func drain(t *testing.T, seq iter.Seq2[llm.StreamEvent, error]) (string, bool) {
	t.Helper()
	var text strings.Builder
	tool := false
	for e, err := range seq {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if e.Type == llm.SETextDelta {
			text.WriteString(e.Text)
		}
		if e.Type == llm.SEToolUseStart {
			tool = true
		}
	}
	return text.String(), tool
}

func TestDSMLGuardRetriesBrokenReply(t *testing.T) {
	inner := &sequenceProvider{replies: [][]llm.StreamEvent{textReply(brokenTail), toolReply()}}
	text, tool := drain(t, withDSMLGuard(inner).Stream(context.Background(), llm.CompletionRequest{}))
	if len(inner.reqs) != 2 || !tool || text != "Let me look." {
		t.Fatalf("calls=%d tool=%v text=%q", len(inner.reqs), tool, text)
	}
}

func TestDSMLGuardGivesUpWithMarkupRemoved(t *testing.T) {
	// a tag split across two deltas
	inner := &sequenceProvider{replies: [][]llm.StreamEvent{textReply("Let me look at the 500 body.</｜DS", "ML｜ parameter>\n</｜DSML｜ invoke>\n</｜DSML｜ calls>")}}
	text, tool := drain(t, withDSMLGuard(inner).Stream(context.Background(), llm.CompletionRequest{}))
	if len(inner.reqs) != dsmlRetries+1 || tool || text != "Let me look at the 500 body." {
		t.Fatalf("calls=%d tool=%v text=%q", len(inner.reqs), tool, text)
	}
}

func TestDSMLGuardPassesCleanReplies(t *testing.T) {
	inner := &sequenceProvider{replies: [][]llm.StreamEvent{textReply("All ", "done.")}}
	text, _ := drain(t, withDSMLGuard(inner).Stream(context.Background(), llm.CompletionRequest{}))
	if len(inner.reqs) != 1 || text != "All done." {
		t.Fatalf("calls=%d text=%q", len(inner.reqs), text)
	}
}

func TestDSMLGuardScrubsHistoryWithoutMutatingCaller(t *testing.T) {
	inner := &sequenceProvider{replies: [][]llm.StreamEvent{textReply("ok")}}
	req := llm.CompletionRequest{Messages: []llm.Message{
		llm.UserText("again the </｜DSML｜ calls>"),
		{Role: llm.RoleAssistant, Content: []llm.ContentBlock{llm.TextBlock(brokenTail)}},
	}}
	drain(t, withDSMLGuard(inner).Stream(context.Background(), req))
	if got := inner.reqs[0].Messages[1].Content[0].Text; got != "Let me look at the 500 body." {
		t.Fatalf("history sent: %q", got)
	}
	if req.Messages[1].Content[0].Text != brokenTail {
		t.Fatal("caller's history was changed")
	}
	if inner.reqs[0].Messages[0].Content[0].Text != "again the </｜DSML｜ calls>" {
		t.Fatal("user text must be left alone")
	}
}

func TestDSMLGuardComplete(t *testing.T) {
	inner := &sequenceProvider{replies: [][]llm.StreamEvent{textReply(brokenTail), toolReply()}}
	msg, _, _, err := withDSMLGuard(inner).Complete(context.Background(), llm.CompletionRequest{})
	if err != nil || len(inner.reqs) != 2 || !strings.Contains(string(msg.Content[len(msg.Content)-1].Type), "tool_use") {
		t.Fatalf("err=%v calls=%d msg=%+v", err, len(inner.reqs), msg)
	}
}
