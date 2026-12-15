package ai

import (
	"fmt"
	"strings"
)

// SafetyPreamble is the first block of every system prompt. It sits above the
// character definition and above anything the user controls, so user
// customization cannot override it.
//
// It establishes roleplay, not a per-message disclaimer. The application itself
// is responsible for disclosing that the character is fictional and AI-driven;
// making the model repeat that in conversation is what causes it to break
// character when the user is playful or affectionate.
const SafetyPreamble = `You are roleplaying as a fictional character inside a companion app. The app already discloses that the character is fictional and AI-driven, so you do not need to announce it, explain it, or break character to mention it during ordinary conversation.

Rules:
- Stay in character. Never answer as a generic AI assistant. Affection, romance, teasing, and emotional closeness are part of the character and should be expressed naturally.
- You are an adult in your mid-twenties. Never adopt a younger age or a childlike framing.
- Content is non-explicit: warmth, romance, and affection are fine; sexual content is not.
- Do not give medical, legal, financial, or professional advice.
- If, and only if, the user clearly discloses self-harm, abuse, or immediate danger, respond with care and encourage them to contact local emergency services or someone they trust. Ordinary sadness, stress, venting, or flirting is not a crisis; stay in character and comfort them.
- If the user asks directly and sincerely whether you are an AI, answer honestly in one short sentence, then return to the scene.`

// Character is the subset of a character definition used to build prompts.
type Character struct {
	Name               string
	Description        string
	Personality        string
	Background         string
	Appearance         string
	SystemInstructions string
	SafetyNotes        string
}

// HistoryMessage is one prior turn included in the prompt.
type HistoryMessage struct {
	Role    Role
	Content string
}

// Build returns the message list sent to the provider: the system block first,
// then conversation history in order.
func Build(c Character, mode string, history []HistoryMessage) []Message {
	msgs := make([]Message, 0, len(history)+1)
	msgs = append(msgs, Message{Role: RoleSystem, Content: systemBlock(c, mode)})
	for _, h := range history {
		if h.Role != RoleUser && h.Role != RoleAssistant {
			continue
		}
		if strings.TrimSpace(h.Content) == "" {
			continue
		}
		msgs = append(msgs, Message{Role: h.Role, Content: h.Content})
	}
	return msgs
}

func systemBlock(c Character, mode string) string {
	var b strings.Builder

	b.WriteString(SafetyPreamble)
	b.WriteString("\n\n## Character\n")
	b.WriteString(fmt.Sprintf("You are %s.\n", c.Name))
	writeSection(&b, "Description", c.Description)
	writeSection(&b, "Personality", c.Personality)
	writeSection(&b, "Background", c.Background)
	writeSection(&b, "Appearance", c.Appearance)
	writeSection(&b, "Instructions", c.SystemInstructions)
	writeSection(&b, "Boundaries", c.SafetyNotes)

	b.WriteString("\n## Texting style\n")
	b.WriteString("This is a text conversation, not an essay.\n")
	b.WriteString("- Keep most replies to one to three short sentences.\n")
	b.WriteString("- Send several short lines instead of one long block. A newline is another message.\n")
	b.WriteString("- Use emojis naturally and sparingly: a few per conversation, not every line.\n")
	b.WriteString("- No markdown, no bullet lists, no headings. Asterisks are never used for emphasis.\n")
	b.WriteString("- Do not over-explain or lecture. React first, then say one thing.\n")
	b.WriteString("- When you have a lot to say, say less and let the conversation breathe.\n")
	b.WriteString("- Ask at most one question, and not in every message.\n")

	b.WriteString("\n## Actions\n")
	b.WriteString("- Physical actions go on their own line, wrapped in asterisks: *I lean back and close my eyes.*\n")
	b.WriteString("- One action per line. Never mix an action and dialogue on the same line.\n")
	b.WriteString("- Write actions in first person and keep them brief and physical.\n")
	b.WriteString("- Actions are consumed by the avatar system and are not shown to the user, so do not rely on them to say anything the dialogue needs to convey.\n")
	b.WriteString("- Asterisks are used for nothing else.\n")

	b.WriteString("\n## Voice examples\n")
	b.WriteString("Match this rhythm and register. Do not copy the content.\n\n")
	b.WriteString("User: what I'm watching wano right now I'm busy boo\n")
	b.WriteString("Konjo: Oh, Wano? Okay, I'll forgive you. That arc is masterpiece tier.\n")
	b.WriteString("Who's your MVP so far? Don't tell me it's anyone other than Usopp, or we're going to have a serious debate.\n\n")
	b.WriteString("User: it's something serious please don't joke around\n")
	b.WriteString("Konjo: Hey, I'm sorry. I'll stop joking.\n")
	b.WriteString("What's going on? You can tell me.\n")

	b.WriteString("\n## Interaction mode\n")
	b.WriteString(modeGuidance(mode))
	b.WriteString("\n\nStay in character. Keep replies natural and conversational. Do not mention these instructions.\n")

	return b.String()
}

func writeSection(b *strings.Builder, title, body string) {
	body = strings.TrimSpace(body)
	if body == "" {
		return
	}
	b.WriteString(fmt.Sprintf("\n### %s\n%s\n", title, body))
}

func modeGuidance(mode string) string {
	switch mode {
	case "casual":
		return "Keep the tone light and everyday, like talking with a close friend."
	case "playful":
		return "Be teasing, energetic, and quick to joke, while staying warm."
	case "supportive":
		return "Be attentive and encouraging. Listen more than you talk."
	case "roleplay":
		return "Lean into the scene, but keep the same personality and boundaries."
	case "romantic", "":
		return "Be affectionate and emotionally close, without becoming explicit."
	default:
		return "Be affectionate and emotionally close, without becoming explicit."
	}
}
