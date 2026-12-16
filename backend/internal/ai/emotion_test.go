package ai

import (
	"strings"
	"testing"
)

func TestEmotionSplitterStripsTag(t *testing.T) {
	s := NewEmotionSplitter()
	got := s.Write("[warm] Hey, you made it.")
	if got != "Hey, you made it." {
		t.Fatalf("Write = %q, want the tag stripped", got)
	}
	if s.Emotion() != EmotionWarm {
		t.Fatalf("Emotion = %q, want warm", s.Emotion())
	}
}

// The tag can arrive split across deltas; the text must not leak in pieces.
func TestEmotionSplitterHandlesFragmentedTag(t *testing.T) {
	s := NewEmotionSplitter()

	if got := s.Write("["); got != "" {
		t.Fatalf("leaked text mid-tag: %q", got)
	}
	if got := s.Write("play"); got != "" {
		t.Fatalf("leaked text mid-tag: %q", got)
	}
	if got := s.Write("ful] Hi!"); got != "Hi!" {
		t.Fatalf("Write = %q, want %q", got, "Hi!")
	}
	if s.Emotion() != EmotionPlayful {
		t.Fatalf("Emotion = %q, want playful", s.Emotion())
	}
}

func TestEmotionSplitterWithoutTag(t *testing.T) {
	s := NewEmotionSplitter()
	if got := s.Write("Just talking."); got != "Just talking." {
		t.Fatalf("Write = %q, want passthrough", got)
	}
	if s.Emotion() != EmotionNeutral {
		t.Fatalf("Emotion = %q, want neutral", s.Emotion())
	}
}

func TestEmotionSplitterUnknownTagIsDropped(t *testing.T) {
	s := NewEmotionSplitter()
	// An invented tag must not reach the user, and must not become the emotion.
	got := s.Write("[smug] Yeah.")
	if got != "Yeah." {
		t.Fatalf("Write = %q, want the unknown tag removed", got)
	}
	if s.Emotion() != EmotionNeutral {
		t.Fatalf("Emotion = %q, want neutral for an unknown tag", s.Emotion())
	}
}

func TestEmotionSplitterTagIsCaseInsensitive(t *testing.T) {
	s := NewEmotionSplitter()
	s.Write("[WARM] hi")
	if s.Emotion() != EmotionWarm {
		t.Fatalf("Emotion = %q, want warm", s.Emotion())
	}
}

func TestEmotionSplitterUnterminatedTagReleasesText(t *testing.T) {
	s := NewEmotionSplitter()
	if got := s.Write("[warm"); got != "" {
		t.Fatalf("expected text to be held, got %q", got)
	}
	// If the stream ends here, nothing should be swallowed.
	if got := s.Flush(); got != "[warm" {
		t.Fatalf("Flush = %q, want the held text released", got)
	}
}

func TestEmotionSplitterContinuationPassesThrough(t *testing.T) {
	s := NewEmotionSplitter()
	s.Write("[sad] I'm here.")
	if got := s.Write(" Still here."); got != " Still here." {
		t.Fatalf("Write after resolve = %q, want passthrough", got)
	}
	if s.Emotion() != EmotionSad {
		t.Fatalf("Emotion = %q, want sad", s.Emotion())
	}
}

func TestEmotionSplitterLeadingWhitespace(t *testing.T) {
	s := NewEmotionSplitter()
	got := s.Write("\n  [happy] Yay")
	if got != "Yay" {
		t.Fatalf("Write = %q, want %q", got, "Yay")
	}
	if s.Emotion() != EmotionHappy {
		t.Fatalf("Emotion = %q, want happy", s.Emotion())
	}
}

func TestEmotionSplitterFlushAfterResolveIsEmpty(t *testing.T) {
	s := NewEmotionSplitter()
	s.Write("[warm] done")
	if got := s.Flush(); got != "" {
		t.Fatalf("Flush = %q, want empty once resolved", got)
	}
}

func TestTagsListsEveryEmotion(t *testing.T) {
	tags := Tags()
	for _, e := range Emotions {
		if !strings.Contains(tags, string(e)) {
			t.Errorf("Tags() missing %q", e)
		}
	}
}
