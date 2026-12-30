package test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"bible-quest/src/api"
	constellation "github.com/RyannKim327/constellation"
)

func TestCharacterRosterHasAtLeastTwentyGuides(t *testing.T) {
	s := requireStore(t)

	characters, err := s.Characters()
	if err != nil {
		t.Fatalf("load characters: %v", err)
	}
	if len(characters) < 20 {
		t.Fatalf("character roster has %d guides, want at least 20", len(characters))
	}

	pooled := make(map[string]bool)
	for _, level := range api.Difficulties {
		pool, err := s.CharacterPool(level)
		if err != nil {
			t.Fatalf("load %s character pool: %v", level, err)
		}
		for _, character := range pool {
			pooled[character.Key] = true
		}
	}

	seen := make(map[string]bool, len(characters))
	for _, character := range characters {
		if seen[character.Key] {
			t.Errorf("duplicate character key %q", character.Key)
		}
		seen[character.Key] = true

		if !pooled[character.Key] {
			t.Errorf("character %q is not in any difficulty pool", character.Key)
		}
	}
}

func TestNextCharacterUsesDifficultyPools(t *testing.T) {
	s := requireStore(t)

	for _, level := range api.Difficulties {
		pool, err := s.CharacterPool(level)
		if err != nil {
			t.Fatalf("load %s character pool: %v", level, err)
		}
		if len(pool) == 0 {
			t.Fatalf("difficulty %s has no characters", level)
		}

		seen := make(map[string]bool)
		for i := 0; i < 12; i++ {
			character := api.NextCharacter(level)
			found := false
			for _, expected := range pool {
				if character.Key == expected.Key && character.Name == expected.Name && character.Role == expected.Role && character.Verse == expected.Verse {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("difficulty %s returned unknown character: %+v", level, character)
			}
			seen[character.Key] = true
		}

		if len(seen) < 2 {
			t.Errorf("difficulty %s reused one character for every round", level)
		}
	}
}

func TestNextCharacterAvoidsImmediateRepeat(t *testing.T) {
	for _, level := range api.Difficulties {
		first := api.NextCharacter(level)
		second := api.NextCharacter(level)
		if first.Key == second.Key {
			t.Errorf("difficulty %s repeated %s back-to-back", level, first.Key)
		}
	}
}

func TestGuessTheMistakeRoundHasCharacter(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/guess-the-mistake?difficulty=hard", nil)
	recorder := httptest.NewRecorder()
	api.GuessTheMistakePassageHandler((*constellation.Request)(request), recorder)

	if recorder.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want 200", recorder.Code)
	}

	var round struct {
		Character api.CharacterNote `json:"character"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &round); err != nil {
		t.Fatalf("decode round: %v", err)
	}
	if round.Character.Key == "" || round.Character.Name == "" {
		t.Fatalf("round has no character guide: %+v", round)
	}
}
