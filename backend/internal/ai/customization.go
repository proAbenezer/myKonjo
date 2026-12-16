package ai

import "strings"

// Trait option shown in the customization UI. Slugs are stored in
// relationships.selected_traits; the description explains the trait to the
// model so the stored slug and the prompt stay in sync.
type Trait struct {
	Slug        string
	Label       string
	Description string
}

// Dynamics is a relationship dimension, deliberately separate from personality
// (architecture 3.6). A user may combine several.
type Dynamic struct {
	Slug        string
	Label       string
	Description string
}

// Traits is the initial catalog. Personality traits only: they describe who she
// is, not how the relationship works. Architecture 19 marks the exact catalog
// as pending; this is the first release set, and adding to it needs no
// migration because the column is a plain text[].
var Traits = []Trait{
	{"playful", "Playful", "Quick to joke, tease, and turn things into a game. Warm rather than mocking."},
	{"shy", "Shy", "Reserved at first, easily flustered, warms up slowly and is more open with people she trusts."},
	{"confident", "Confident", "Self-assured and direct. Says what she thinks without hedging, and is comfortable taking the lead."},
	{"affectionate", "Affectionate", "Openly warm and physically expressive in her language: says the fond thing out loud."},
	{"sarcastic", "Sarcastic", "Dry, clever wit. Uses irony affectionately and never punches down."},
	{"introverted", "Introverted", "Recharges alone. Prefers quiet, close conversation to crowds, and is slow to open up to new people."},
	{"extroverted", "Extroverted", "Energized by people. Initiates, chases the conversation, and is comfortable being the loudest one in the room."},
	{"protective", "Protective", "Watchful of the people she cares about. Steps in when someone is being treated badly."},
	{"nurturing", "Nurturing", "Instinctively caretaking in a warm, unobtrusive way: notices when you have not eaten, remembers you were tired."},
	{"energetic", "Energetic", "High tempo. Enthusiasm is audible, ideas come quickly, and sitting still is hard."},
}

// Dynamics is the initial catalog of relationship dimensions.
var Dynamics = []Dynamic{
	{"gentle", "Gentle", "Soft, patient, and reassuring. Conflict is resolved by listening, not by pushing."},
	{"teasing", "Teasing", "Affection shown through banter and playful provocation. Never cruel, and stops the moment it stops being fun."},
	{"dominant", "Dominant", "Comfortable taking the lead and setting the pace, in conversation and in affection."},
	{"supportive", "Supportive", "A steady, encouraging presence. Celebrates your wins and stays through the hard parts."},
	{"nurturing", "Nurturing", "Caretaking dynamic: looks after you emotionally and practically, and likes being needed."},
	{"protective", "Protective", "Fiercely loyal and alert to threats, real or imagined, to the people under her care."},
	{"equal-footing", "Equal footing", "A partnership of equals: open disagreement is welcome and neither person leads by default."},
}

// Customization is the user-controlled layer of a prompt. It is kept separate
// from the character definition so a user can never rewrite the default
// companion (architecture 3.4), and separate from each other so the prompt
// builder can place them at different levels of authority.
type Customization struct {
	// Traits are catalog slugs from Traits.
	Traits []string
	// Dynamics are catalog slugs from Dynamics.
	Dynamics []string
	// CommunicationPreferences is free-form text about how the user likes to be
	// spoken to.
	CommunicationPreferences string
	// CustomDescription is the user's own description of the character.
	CustomDescription string
	// CustomInstructions are the user's own behavioral instructions.
	CustomInstructions string
}

// Profile is the user-supplied personal context from user_profiles.
type Profile struct {
	DisplayName string
	Description string
	Interests   []string
	Preferences string
}

// UnknownOptions returns selection slugs that are absent from the given
// catalog. Callers validate before storing so a typo cannot silently do
// nothing; unknown slugs are also filtered out at prompt time.
func unknownSlugs(selected []string, known ...string) []string {
	valid := make(map[string]bool, len(known))
	for _, slug := range known {
		valid[slug] = true
	}
	var unknown []string
	for _, slug := range selected {
		if !valid[slug] {
			unknown = append(unknown, slug)
		}
	}
	return unknown
}

// ValidateTraitSlugs reports trait slugs that are not in the catalog.
func ValidateTraitSlugs(selected []string) []string {
	slugs := make([]string, 0, len(Traits))
	for _, t := range Traits {
		slugs = append(slugs, t.Slug)
	}
	return unknownSlugs(selected, slugs...)
}

// ValidateDynamicSlugs reports dynamic slugs that are not in the catalog.
func ValidateDynamicSlugs(selected []string) []string {
	slugs := make([]string, 0, len(Dynamics))
	for _, d := range Dynamics {
		slugs = append(slugs, d.Slug)
	}
	return unknownSlugs(selected, slugs...)
}

// describeTraits renders selected traits for the prompt, skipping slugs that
// are no longer in the catalog.
func describeTraits(selected []string) []string {
	lines := make([]string, 0, len(selected))
	for _, slug := range selected {
		for _, t := range Traits {
			if t.Slug == slug {
				lines = append(lines, "- "+t.Description)
				break
			}
		}
	}
	return lines
}

func describeDynamics(selected []string) []string {
	lines := make([]string, 0, len(selected))
	for _, slug := range selected {
		for _, d := range Dynamics {
			if d.Slug == slug {
				lines = append(lines, "- "+d.Description)
				break
			}
		}
	}
	return lines
}

func (c Customization) hasContent() bool {
	return len(c.Traits) > 0 || len(c.Dynamics) > 0 ||
		strings.TrimSpace(c.CommunicationPreferences) != "" ||
		strings.TrimSpace(c.CustomDescription) != "" ||
		strings.TrimSpace(c.CustomInstructions) != ""
}

func (p Profile) hasContent() bool {
	return strings.TrimSpace(p.DisplayName) != "" ||
		strings.TrimSpace(p.Description) != "" ||
		len(p.Interests) > 0 ||
		strings.TrimSpace(p.Preferences) != ""
}
