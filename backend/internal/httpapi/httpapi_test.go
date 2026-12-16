package httpapi

import (
	"strings"
	"testing"

	"mykonjo/backend/internal/store"
)

func TestCleanList(t *testing.T) {
	got := cleanList([]string{" a ", "a", "", "   ", "b", "c"}, 3, 10)
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("cleanList = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("cleanList = %v, want %v", got, want)
		}
	}
}

func TestCleanListDropsOverlongEntries(t *testing.T) {
	got := cleanList([]string{"short", "this one is far too long"}, 10, 10)
	if len(got) != 1 || got[0] != "short" {
		t.Fatalf("expected only the short entry, got %v", got)
	}
}

func TestCleanListAlwaysReturnsNonNil(t *testing.T) {
	if got := cleanList(nil, 5, 5); got == nil {
		t.Fatal("cleanList(nil) returned nil; JSON would encode it as null")
	}
}

func TestValidateProfile(t *testing.T) {
	cases := []struct {
		name    string
		profile store.Profile
		wantErr bool
	}{
		{"empty", store.Profile{}, false},
		{"display name at limit", store.Profile{DisplayName: strings.Repeat("a", 80)}, false},
		{"display name too long", store.Profile{DisplayName: strings.Repeat("a", 81)}, true},
		{"description too long", store.Profile{Description: strings.Repeat("a", maxTextRunes+1)}, true},
		{"preferences too long", store.Profile{Preferences: strings.Repeat("a", maxTextRunes+1)}, true},
		{"too many interests", store.Profile{Interests: make([]string, maxInterests+1)}, true},
		{"multibyte name counts runes", store.Profile{DisplayName: strings.Repeat("é", 80)}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateProfile(tc.profile)
			if (err != nil) != tc.wantErr {
				t.Fatalf("validateProfile error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestProfilePayloadRoundTrip(t *testing.T) {
	in := profilePayload{
		DisplayName: "  Konjo  ",
		Description: " hi ",
		Interests:   []string{" anime ", "anime", ""},
		Preferences: " short ",
	}
	got := in.toStore()

	if got.DisplayName != "Konjo" {
		t.Errorf("DisplayName = %q, want trimmed", got.DisplayName)
	}
	if len(got.Interests) != 1 {
		t.Errorf("Interests = %v, want deduplicated to one", got.Interests)
	}
}

func TestProfileJSONNeverReturnsNilInterests(t *testing.T) {
	out := profileJSON(store.Profile{})
	if out.Interests == nil {
		t.Fatal("interests would encode as null instead of []")
	}
}

func TestRelationshipJSONNeverReturnsNilSlices(t *testing.T) {
	out := relationshipJSON(store.Relationship{})
	if out.Traits == nil || out.Dynamics == nil {
		t.Fatal("traits or dynamics would encode as null instead of []")
	}
}
