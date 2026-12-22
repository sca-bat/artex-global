package agent

import (
	"context"
	"iter"
	"log"
	"regexp"
	"strings"

	"github.com/Autumn-27/norma/llm"
)

// dsmlGuard works around DeepSeek models (seen with deepseek-v4-1-flash behind
// an OpenAI-compatible endpoint) that sometimes end a turn with the raw closing
// tags of a DSML tool call ("</｜DSML｜ parameter></｜DSML｜ invoke></｜DSML｜ calls>")
// and no call at all. The endpoint has nothing to parse, so the reply comes back
// as plain text with no tool_calls, and the agent loop takes it for a final
// answer: the conversation stops. Kept in the history, the tags also make the
// model repeat them.
//
// The guard:
//   - removes DSML markup from the assistant text sent back in the history;
//   - buffers each reply and, when it has DSML markup but no tool call, asks
//     again (dsmlRetries times) instead of handing it to the agent loop;
//   - if every attempt is broken, returns the last one with the markup removed.
//
// Buffering means a reply reaches the caller once it is complete rather than
// token by token.
type dsmlGuard struct {
	inner   llm.Provider
	retries int
}

const dsmlRetries = 2

const dsmlMarker = "｜DSML｜"

var dsmlTag = regexp.MustCompile(`</?｜DSML｜[^>]*>`)

func withDSMLGuard(p llm.Provider) llm.Provider {
	return &dsmlGuard{inner: p, retries: dsmlRetries}
}

func stripDSML(s string) string {
	if !strings.Contains(s, dsmlMarker) {
		return s
	}
	return strings.TrimRight(dsmlTag.ReplaceAllString(s, ""), " \t\r\n")
}

// scrubHistory returns req with DSML markup removed from assistant text blocks,
// without changing the caller's messages.
func scrubHistory(req llm.CompletionRequest) llm.CompletionRequest {
	var msgs []llm.Message
	for i, m := range req.Messages {
		if m.Role != llm.RoleAssistant {
			continue
		}
		copied := false
		for j, b := range m.Content {
			if b.Type != llm.BlockText || !strings.Contains(b.Text, dsmlMarker) {
				continue
			}
			if msgs == nil {
				msgs = append([]llm.Message(nil), req.Messages...)
			}
			if !copied {
				msgs[i].Content = append([]llm.ContentBlock(nil), m.Content...)
				copied = true
			}
			msgs[i].Content[j].Text = stripDSML(b.Text)
		}
	}
	if msgs != nil {
		req.Messages = msgs
	}
	return req
}

func (g *dsmlGuard) Stream(ctx context.Context, req llm.CompletionRequest) iter.Seq2[llm.StreamEvent, error] {
	req = scrubHistory(req)
	return func(yield func(llm.StreamEvent, error) bool) {
		var events []llm.StreamEvent
		for attempt := 0; ; attempt++ {
			events = events[:0]
			var text strings.Builder
			toolUse := false
			for ev, err := range g.inner.Stream(ctx, req) {
				if err != nil {
					// Hand over what came before the error, then the error itself.
					for _, e := range events {
						if !yield(e, nil) {
							return
						}
					}
					yield(ev, err)
					return
				}
				events = append(events, ev)
				switch ev.Type {
				case llm.SETextDelta:
					text.WriteString(ev.Text)
				case llm.SEToolUseStart:
					toolUse = true
				}
			}
			broken := !toolUse && strings.Contains(text.String(), dsmlMarker)
			if !broken {
				break
			}
			if attempt >= g.retries || ctx.Err() != nil {
				log.Printf("[dsml-guard] reply still has stray DSML tool-call markup after %d attempt(s): returning it with the markup removed", attempt+1)
				events = stripTextEvents(events, text.String())
				break
			}
			log.Printf("[dsml-guard] reply has stray DSML tool-call markup and no tool call (attempt %d): asking again", attempt+1)
		}
		for _, e := range events {
			if !yield(e, nil) {
				return
			}
		}
	}
}

// stripTextEvents replaces the text deltas with one delta holding the whole
// text without DSML markup (a tag can be split across deltas), placed where the
// first text delta was.
func stripTextEvents(events []llm.StreamEvent, text string) []llm.StreamEvent {
	out := make([]llm.StreamEvent, 0, len(events))
	placed := false
	for _, e := range events {
		if e.Type != llm.SETextDelta {
			out = append(out, e)
			continue
		}
		if !placed {
			placed = true
			if clean := stripDSML(text); clean != "" {
				out = append(out, llm.StreamEvent{Type: llm.SETextDelta, Text: clean})
			}
		}
	}
	return out
}

func (g *dsmlGuard) Complete(ctx context.Context, req llm.CompletionRequest) (llm.Message, string, llm.Usage, error) {
	req = scrubHistory(req)
	for attempt := 0; ; attempt++ {
		msg, stop, usage, err := g.inner.Complete(ctx, req)
		if err != nil || !messageBroken(msg) {
			return msg, stop, usage, err
		}
		if attempt >= g.retries || ctx.Err() != nil {
			log.Printf("[dsml-guard] reply still has stray DSML tool-call markup after %d attempt(s): returning it with the markup removed", attempt+1)
			content := make([]llm.ContentBlock, 0, len(msg.Content))
			for _, b := range msg.Content {
				if b.Type == llm.BlockText {
					b.Text = stripDSML(b.Text)
					if b.Text == "" {
						continue
					}
				}
				content = append(content, b)
			}
			msg.Content = content
			return msg, stop, usage, nil
		}
		log.Printf("[dsml-guard] reply has stray DSML tool-call markup and no tool call (attempt %d): asking again", attempt+1)
	}
}

func messageBroken(msg llm.Message) bool {
	broken := false
	for _, b := range msg.Content {
		switch {
		case b.Type == llm.BlockToolUse:
			return false
		case b.Type == llm.BlockText && strings.Contains(b.Text, dsmlMarker):
			broken = true
		}
	}
	return broken
}
