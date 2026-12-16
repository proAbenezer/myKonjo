package ai

import (
	"strings"
	"testing"
)

func TestValidateTraitSlugs(t *testing.T) {
	if unknown := ValidateTraitSlugs([]string{"playful", "confident"}); len(unknown) != 0 {
		t.Fatalf("known traits rejected: %v", unknown)
	}

	got := ValidateTraitSlugs([]string{"playful", "chaotic"})
	if len(got) != 1 || got[0] != "chaotic" {
		t.Fatalf("unknown traits not reported: %v", got)
	}
}

func TestValidateDynamicSlugs(t *testing.T) {
	if unknown := ValidateDynamicSlugs([]string{"gentle", "teasing"}); len(unknown) != 0 {
		t.Fatalf("known dynamics rejected: %v", unknown)
	}

	got := ValidateDynamicSlugs([]string{"cook"})
	if len(got) != 1 || got[0] != "cook" {
		t.Fatalf("unknown dynamics not reported: %v", got)
	}
}

func TestCatalogHasNoDuplicateSlugs(t *testing.T) {
	seen := make(map[string]bool, len(Traits)+len(Dynamics))
	for _, tr := range Traits {
		if seen["trait:"+tr.Slug] {
			t.Fatalf("duplicate trait slug %q", tr.Slug)
		}
		seen["trait:"+tr.Slug] = true
		if tr.Slug == "" || tr.Label == "" || tr.Description == "" {
			t.Fatalf("incomplete trait: %+v", tr)
		}
	}
	for _, d := range Dynamics {
		if seen["dynamic:"+d.Slug] {
			t.Fatalf("duplicate dynamic slug %q", d.Slug)
		}
		seen["dynamic:"+d.Slug] = true
		if d.Slug == "" || d.Label == "" || d.Description == "" {
			t.Fatalf("incomplete dynamic: %+v", d)
		}
	}
}

func TestBuildWithContextLayersCustomization(t *testing.T) {
	char := Character{Name: "Konjo", Personality: "Warm and teasing."}
	ctx := Context{
		Mode: "playful",
		Profile: Profile{
			DisplayName: "Abe",
			Description: "Builds things at night.",
			Interests:   []string{"One Piece", "lo-fi"},
			Preferences: "Short messages.",
		},
		Customization: Customization{
			Traits:                   []string{"playful", "playful"},
			Dynamics:                 []string{"nurturing"},
			CommunicationPreferences: "Be blunt.",
			CustomDescription:        "Always drinks coffee.",
			CustomInstructions:       "Never call me buddy.",
		},
	}

	msgs := BuildWithContext(char, ctx, []HistoryMessage{{Role: RoleUser, Content: "hey"}})
	if len(msgs) != 2 {
		t.Fatalf("want system + one history message, got %d", len(msgs))
	}

	system := msgs[0].Content
	for _, want := range []string{
		"Konjo",
		"Warm and teasing.",
		"How they've shaped you",
		"Be blunt.",
		"Always drinks coffee.",
		"Never call me buddy.",
		"About the person you're talking to",
		"Abe",
		"One Piece",
		"Short messages.",
		"Be teasing, energetic", // mode guidance for "playful"
	} {
		if !strings.Contains(system, want) {
			t.Errorf("system prompt missing %q", want)
		}
	}

	// The safety preamble must come before anything user-controlled.
	if !strings.HasPrefix(system, SafetyPreamble) {
		t.Error("safety preamble is not first")
	}
	if strings.Index(system, SafetyPreamble) > strings.Index(system, "Be blunt.") {
		t.Error("user customization appears before the safety preamble")
	}
}

func TestBuildWithContextEmptyLayers(t *testing.T) {
	char := Character{Name: "Konjo"}
	msgs := BuildWithContext(char, Context{Mode: "romantic"}, nil)

	if len(msgs) != 1 {
		t.Fatalf("want only the system message, got %d", len(msgs))
	}
	system := msgs[0].Content
	if strings.Contains(system, "How they've shaped you") {
		t.Error("empty customization produced a section")
	}
	if strings.Contains(system, "About the person you're talking to") {
		t.Error("empty profile produced a section")
	}
}

func TestBuildStillWorks(t *testing.T) {
	// The Phase 2 entry point must keep its old behavior.
	msgs := Build(Character{Name: "Konjo"}, "romantic", []HistoryMessage{{Role: RoleUser, Content: "hi"}})
	if len(msgs) != 2 || msgs[0].Role != RoleSystem || msgs[1].Content != "hi" {
		t.Fatalf("unexpected message list: %+v", msgs)
	}
}

func TestBuildDropsEmptyHistory(t *testing.T) {
	msgs := Build(Character{Name: "Konjo"}, "romantic", []HistoryMessage{
		{Role: RoleUser, Content: "   "},
		{Role: RoleSystem, Content: "ignored"},
		{Role: RoleUser, Content: "real"},
	})
	if len(msgs) != 2 {
		t.Fatalf("want system + 1 history message, got %d", len(msgs))
	}
}

func TestDescribeTraitsSkipsUnknown(t *testing.T) {
	lines := describeTraits([]string{"playful", "chaotic"})
	if len(lines) != 1 {
		t.Fatalf("want 1 described trait, got %d: %v", len(lines), lines)
	}
	if !strings.Contains(lines[0], "Quick to joke") {
		t.Errorf("unexpected trait description: %q", lines[0])
	}
}
