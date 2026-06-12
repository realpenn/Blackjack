package cards

import "testing"

func mustCards(t *testing.T, raw ...string) []Card {
	t.Helper()
	out := make([]Card, 0, len(raw))
	for _, r := range raw {
		c, err := ParseCard(r)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, c)
	}
	return out
}

func TestCardsStringUsesChineseDisplay(t *testing.T) {
	cards := mustCards(t, "AS", "TD", "3C", "QH")
	got := CardsString(cards)
	want := "♠️A ♦️10 ♣️3 ♥️Q"
	if got != want {
		t.Fatalf("CardsString() = %q, want %q", got, want)
	}
}

func TestNewDeckHas52UniqueCards(t *testing.T) {
	deck := NewDeck()
	if len(deck) != 52 {
		t.Fatalf("deck size = %d, want 52", len(deck))
	}
	seen := map[Card]bool{}
	for _, c := range deck {
		if seen[c] {
			t.Fatalf("duplicate card %v", c)
		}
		seen[c] = true
	}
}
