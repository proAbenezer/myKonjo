package ai

import "strings"

// Emotion tags drive the avatar, not the text. The model is asked to prefix a
// reply with one bracketed tag, e.g. "[warm] Oh, hi." The tag is stripped before
// the text reaches the chat UI and stored as metadata instead, so the renderer
// and the transcript stay independent (architecture 10.4).
//
// The set is deliberately small: every tag has to be one the avatar can
// actually express, and an unrecognised tag is dropped rather than guessed at.

// Emotion is the avatar's expression for one assistant message.
type Emotion string

const (
	EmotionNeutral   Emotion = "neutral"
	EmotionWarm      Emotion = "warm"
	EmotionHappy     Emotion = "happy"
	EmotionPlayful   Emotion = "playful"
	EmotionShy       Emotion = "shy"
	EmotionSad       Emotion = "sad"
	EmotionConcerned Emotion = "concerned"
	EmotionAngry     Emotion = "angry"
	EmotionThinking  Emotion = "thinking"
)

// Emotions lists the supported tags, used by the prompt so the model is told
// exactly which values are valid.
var Emotions = []Emotion{
	EmotionNeutral,
	EmotionWarm,
	EmotionHappy,
	EmotionPlayful,
	EmotionShy,
	EmotionSad,
	EmotionConcerned,
	EmotionAngry,
	EmotionThinking,
}

func isEmotion(s string) bool {
	for _, e := range Emotions {
		if string(e) == s {
			return true
		}
	}
	return false
}

// Tags returns the tags for the prompt, comma separated.
func Tags() string {
	names := make([]string, 0, len(Emotions))
	for _, e := range Emotions {
		names = append(names, string(e))
	}
	return strings.Join(names, ", ")
}

// EmotionSplitter removes a leading "[tag]" from the model's output.
//
// It must survive the tag arriving in fragments: a provider can emit "[" and
// "warm]" as separate deltas. Text is held back until it is clear whether it
// starts with a tag, and released as soon as the answer is known.
type EmotionSplitter struct {
	emotion Emotion

	buffer   strings.Builder
	resolved bool
}

func NewEmotionSplitter() *EmotionSplitter {
	return &EmotionSplitter{emotion: EmotionNeutral}
}

// Emotion reports the tag found so far, defaulting to neutral.
func (s *EmotionSplitter) Emotion() Emotion {
	return s.emotion
}

// Write consumes a chunk and returns the text that is safe to show.
func (s *EmotionSplitter) Write(chunk string) string {
	if s.resolved {
		return chunk
	}

	s.buffer.WriteString(chunk)
	buf := s.buffer.String()

	// A tag must start the reply. Leading whitespace is allowed.
	trimmed := strings.TrimLeft(buf, " \t\r\n")
	if trimmed == "" {
		return ""
	}
	if !strings.HasPrefix(trimmed, "[") {
		return s.release(buf)
	}

	end := strings.IndexByte(trimmed, ']')
	if end < 0 {
		// Still inside a possible tag. Hold the text until it closes.
		return ""
	}

	candidate := strings.ToLower(strings.TrimSpace(trimmed[1:end]))
	if isEmotion(candidate) {
		s.emotion = Emotion(candidate)
	}
	// Drop the tag whether or not it was recognised: an unknown tag is noise
	// in the transcript, and neutrality is the safe default.
	rest := trimmed[end+1:]
	rest = strings.TrimLeft(rest, " ")
	return s.release(rest)
}

// Flush returns any text still held back when the stream ends.
func (s *EmotionSplitter) Flush() string {
	if s.resolved {
		return ""
	}
	// The reply was only a tag, or an unterminated "[": release whatever was
	// held so nothing the user should see is lost.
	rest := s.buffer.String()
	s.buffer.Reset()
	s.resolved = true
	return rest
}

func (s *EmotionSplitter) release(text string) string {
	s.resolved = true
	s.buffer.Reset()
	return text
}
