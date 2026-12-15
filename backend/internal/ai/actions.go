package ai

import "strings"

// ActionSplitter separates visible dialogue from roleplay action lines.
//
// The model writes physical actions on their own line, wrapped in asterisks:
//
//	*I sit down beside you and close my eyes.*
//
// Actions are routed away from the visible stream and collected so they can be
// stored in message metadata. The chat UI never shows them; the avatar system
// will consume them later.
type ActionSplitter struct {
	pending strings.Builder
	actions []string
}

// Write consumes a chunk and returns the visible dialogue it completed.
func (s *ActionSplitter) Write(chunk string) string {
	s.pending.WriteString(chunk)

	var visible strings.Builder
	for {
		buf := s.pending.String()
		idx := strings.IndexByte(buf, '\n')
		if idx < 0 {
			break
		}
		line := strings.TrimSuffix(buf[:idx], "\r")
		s.pending.Reset()
		s.pending.WriteString(buf[idx+1:])
		s.consumeLine(line, &visible)
	}
	return visible.String()
}

// Flush returns any text still buffered when the stream ends.
func (s *ActionSplitter) Flush() string {
	rest := s.pending.String()
	s.pending.Reset()
	if rest == "" {
		return ""
	}
	var visible strings.Builder
	s.consumeLine(rest, &visible)
	return visible.String()
}

// Actions returns every action line seen so far, without the asterisks.
func (s *ActionSplitter) Actions() []string {
	return s.actions
}

func (s *ActionSplitter) consumeLine(line string, visible *strings.Builder) {
	if action, ok := parseAction(line); ok {
		s.actions = append(s.actions, action)
		return
	}
	visible.WriteString(line)
	visible.WriteString("\n")
}

func parseAction(line string) (string, bool) {
	trimmed := strings.TrimSpace(line)
	if len(trimmed) < 3 {
		return "", false
	}
	if !strings.HasPrefix(trimmed, "*") || !strings.HasSuffix(trimmed, "*") {
		return "", false
	}
	inner := strings.TrimSpace(trimmed[1 : len(trimmed)-1])
	if inner == "" || strings.Contains(inner, "*") {
		return "", false
	}
	return inner, true
}
