package game

// SuggestionResult holds the outcome of resolving a suggestion through the clockwise loop.
type SuggestionResult struct {
	// ShowerIndex is the player who showed a card, or -1 if nobody could.
	ShowerIndex int
	// ShownCard is the card that was shown (name). Empty if nobody showed.
	ShownCard string
	// PassedPlayers is the list of player names who couldn't show a card.
	PassedPlayers []string
}

// ResolveSuggestionOrder returns the order of players to ask (clockwise from current).
func ResolveSuggestionOrder(current int) []int {
	order := make([]int, 0, 3)
	for i := 1; i <= 3; i++ {
		order = append(order, (current+i)%4)
	}
	return order
}

// FindCardByName finds a card by name from the full card list.
func FindCardByName(name string) (Card, bool) {
	for _, c := range AllCards() {
		if c.Name == name {
			return c, true
		}
	}
	return Card{}, false
}

// FindCharacterByName finds a character card by name.
func FindCharacterByName(name string) (Card, bool) {
	for _, c := range Characters {
		if c.Name == name {
			return c, true
		}
	}
	return Card{}, false
}

// FindWeaponByName finds a weapon card by name.
func FindWeaponByName(name string) (Card, bool) {
	for _, c := range Weapons {
		if c.Name == name {
			return c, true
		}
	}
	return Card{}, false
}

// FindRoomByName finds a room card by name.
func FindRoomByName(name string) (Card, bool) {
	for _, c := range Rooms {
		if c.Name == name {
			return c, true
		}
	}
	return Card{}, false
}

// RecordSuggestion adds a history entry for a resolved suggestion.
func (gs *GameState) RecordSuggestion(suggestion Suggestion, showerIndex int, shownCard string, passedPlayers []string) {
	entry := HistoryEntry{
		Turn:           gs.Turn,
		SuggesterIndex: gs.Current,
		SuggesterName:  gs.CurrentPlayer().Name,
		Suggestion:     suggestion,
		ShowerIndex:    showerIndex,
		ShownCard:      shownCard,
		PassedPlayers:  passedPlayers,
	}
	if showerIndex >= 0 {
		entry.ShowerName = gs.Players[showerIndex].Name
	}
	gs.History = append(gs.History, entry)
}
