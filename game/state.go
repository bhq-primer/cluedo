package game

import "fmt"

// NoteMark represents what a player thinks about a card for a given opponent.
type NoteMark int

const (
	NoteUnknown    NoteMark = iota // ?
	NoteHas                        // check
	NoteDoesntHave                 // X
)

func (n NoteMark) String() string {
	switch n {
	case NoteHas:
		return "Y"
	case NoteDoesntHave:
		return "X"
	default:
		return "?"
	}
}

func (n NoteMark) Next() NoteMark {
	return (n + 1) % 3
}

// Suggestion represents a suggestion made by a player.
type Suggestion struct {
	Character Card
	Weapon    Card
	Room      Card
}

func (s Suggestion) String() string {
	return fmt.Sprintf("%s with the %s in the %s", s.Character.Name, s.Weapon.Name, s.Room.Name)
}

// MatchesCard returns true if the given card is part of this suggestion.
func (s Suggestion) MatchesCard(c Card) bool {
	return c.Name == s.Character.Name || c.Name == s.Weapon.Name || c.Name == s.Room.Name
}

// HistoryEntry records a suggestion and its outcome.
type HistoryEntry struct {
	Turn           int
	SuggesterIndex int    // Index of the player who made the suggestion
	SuggesterName  string // Name for display
	Suggestion     Suggestion
	// ShowerIndex is the index of the player who showed a card, or -1 if nobody.
	ShowerIndex int
	ShowerName  string
	// ShownCard is the card that was shown (only visible to the suggester).
	// Empty string if nobody showed a card.
	ShownCard string
	// PassedPlayers lists players who couldn't show a card (for display).
	PassedPlayers []string
}

// Player represents a player in the game.
type Player struct {
	Name    string
	IsHuman bool
	Hand    []Card
	// Notes: map[opponentIndex] -> map[cardName] -> NoteMark
	// Only used by human players.
	Notes map[int]map[string]NoteMark
	// AutoNotes: map[opponentIndex] -> map[cardName] -> bool
	// Tracks which cells were auto-filled and are therefore not editable.
	AutoNotes map[int]map[string]bool
	// PIN: optional 4-digit PIN to protect this player's information.
	// Empty string means no PIN.
	PIN string
	// PINSetupDone: whether this player has been asked about PIN setup.
	PINSetupDone bool
}

// HasCard returns true if the player has the given card in hand.
func (p *Player) HasCard(cardName string) bool {
	for _, c := range p.Hand {
		if c.Name == cardName {
			return true
		}
	}
	return false
}

// MatchingCards returns all cards in hand that match the suggestion.
func (p *Player) MatchingCards(s Suggestion) []Card {
	var matches []Card
	for _, c := range p.Hand {
		if s.MatchesCard(c) {
			matches = append(matches, c)
		}
	}
	return matches
}

// GameState holds the entire state of the game.
type GameState struct {
	Players  [4]*Player
	Solution Solution
	History  []HistoryEntry
	Turn     int // Current turn number (incremented after each player's turn)
	Current  int // Index of the current player (0-3)

	// AIModel is the Claude model to use for AI players.
	AIModel string

	// GameOver flags
	GameOver bool
	Winner   int    // Index of winning player, -1 if no winner
	Message  string // End-game message
}

// NewGameState creates and initializes a new game state.
func NewGameState(numHumans int, aiModel string) *GameState {
	// Pick 4 random character names
	names := PickPlayerCharacters()

	// Deal cards
	deal := Deal()

	gs := &GameState{
		Turn:    1,
		Current: 0,
		AIModel: aiModel,
		Winner:  -1,
	}

	// Create players: first numHumans are human, rest are AI
	for i := 0; i < 4; i++ {
		p := &Player{
			Name:      names[i],
			IsHuman:   i < numHumans,
			Hand:      deal.PlayerHands[i],
			Notes:     make(map[int]map[string]NoteMark),
			AutoNotes: make(map[int]map[string]bool),
		}
		// Initialize notes for human players
		if p.IsHuman {
			allCards := AllCards()
			for j := 0; j < 4; j++ {
				if j == i {
					continue
				}
				p.Notes[j] = make(map[string]NoteMark)
				p.AutoNotes[j] = make(map[string]bool)
				for _, c := range allCards {
					p.Notes[j][c.Name] = NoteUnknown
				}
			}
		}
		gs.Players[i] = p
	}

	gs.Solution = deal.Solution
	return gs
}

// CurrentPlayer returns the player whose turn it is.
func (gs *GameState) CurrentPlayer() *Player {
	return gs.Players[gs.Current]
}

// NextPlayer advances to the next player's turn.
func (gs *GameState) NextPlayer() {
	gs.Current = (gs.Current + 1) % 4
	gs.Turn++
}

// CheckAccusation checks if the accusation matches the solution.
func (gs *GameState) CheckAccusation(s Suggestion) bool {
	return s.Character.Name == gs.Solution.Character.Name &&
		s.Weapon.Name == gs.Solution.Weapon.Name &&
		s.Room.Name == gs.Solution.Room.Name
}

// Accuse handles an accusation from the current player.
func (gs *GameState) Accuse(s Suggestion) {
	gs.GameOver = true
	if gs.CheckAccusation(s) {
		gs.Winner = gs.Current
		gs.Message = fmt.Sprintf("%s correctly accused %s! They win!",
			gs.CurrentPlayer().Name, s.String())
	} else {
		gs.Winner = -1
		gs.Message = fmt.Sprintf("%s incorrectly accused %s. Game over!\n\nThe real solution was: %s with the %s in the %s.",
			gs.CurrentPlayer().Name, s.String(),
			gs.Solution.Character.Name, gs.Solution.Weapon.Name, gs.Solution.Room.Name)
	}
}

// AutoFillNotes scans the game history and auto-fills a human player's notes
// with information that can be deduced:
//   - Cards shown to this player: Y for the shower, X for all other opponents
//   - Passes: X for the passing player on all 3 suggested cards (public info)
//
// AutoFillNotes scans the game history and auto-fills a human player's notes.
// Auto-filled cells override any existing value and become non-editable.
func (gs *GameState) AutoFillNotes(playerIdx int) {
	player := gs.Players[playerIdx]
	if !player.IsHuman {
		return
	}

	// Build the list of opponent indices for this player
	opponents := make([]int, 0, 3)
	for i := 0; i < 4; i++ {
		if i != playerIdx {
			opponents = append(opponents, i)
		}
	}

	for _, h := range gs.History {
		// 1. Cards shown TO this player (private info)
		if h.SuggesterIndex == playerIdx && h.ShownCard != "" && h.ShowerIndex >= 0 {
			// The shower HAS this card
			if player.Notes[h.ShowerIndex] != nil {
				player.Notes[h.ShowerIndex][h.ShownCard] = NoteHas
				player.AutoNotes[h.ShowerIndex][h.ShownCard] = true
			}
			// All other opponents DON'T have this card
			for _, oppIdx := range opponents {
				if oppIdx != h.ShowerIndex {
					if player.Notes[oppIdx] != nil {
						player.Notes[oppIdx][h.ShownCard] = NoteDoesntHave
						player.AutoNotes[oppIdx][h.ShownCard] = true
					}
				}
			}
		}

		// 2. Passes (public info) — the passing player doesn't have any of the 3 suggested cards
		suggestedCards := []string{
			h.Suggestion.Character.Name,
			h.Suggestion.Weapon.Name,
			h.Suggestion.Room.Name,
		}
		for _, passedName := range h.PassedPlayers {
			// Find the player index for this passed player
			passedIdx := -1
			for i, p := range gs.Players {
				if p.Name == passedName {
					passedIdx = i
					break
				}
			}
			if passedIdx < 0 || passedIdx == playerIdx {
				continue // skip if it's us or not found
			}
			if player.Notes[passedIdx] == nil {
				continue
			}
			for _, cardName := range suggestedCards {
				player.Notes[passedIdx][cardName] = NoteDoesntHave
				player.AutoNotes[passedIdx][cardName] = true
			}
		}
	}

	// 3. Logical deduction loop — cascading inferences
	// Rule A: if an opponent's unknown count equals their remaining card count,
	//         all unknowns must be Y (and those cards become X for other opponents)
	// Rule B: if an opponent's Y count equals their hand size,
	//         all unknowns must be X (they already have all their cards)
	// Rule C: if someone showed a card for a suggestion, and 2 of the 3 suggested
	//         cards are ruled out for the shower, the third must be Y
	allCards := AllCards()
	changed := true
	for changed {
		changed = false

		// Rules A and B: hand-size deductions
		for _, oppIdx := range opponents {
			if player.Notes[oppIdx] == nil {
				continue
			}
			handSize := len(gs.Players[oppIdx].Hand)
			yCount := 0
			var unknowns []string
			for _, card := range allCards {
				if player.HasCard(card.Name) {
					// Cards in our hand are implicitly X for all opponents
					continue
				}
				mark := player.Notes[oppIdx][card.Name]
				if mark == NoteHas {
					yCount++
				} else if mark != NoteDoesntHave {
					unknowns = append(unknowns, card.Name)
				}
			}

			remaining := handSize - yCount

			// Rule B: all cards found — remaining unknowns must be X
			if remaining == 0 && len(unknowns) > 0 {
				for _, cardName := range unknowns {
					player.Notes[oppIdx][cardName] = NoteDoesntHave
					player.AutoNotes[oppIdx][cardName] = true
					changed = true
				}
			}

			// Rule A: unknowns exactly match remaining — all must be Y
			if remaining > 0 && len(unknowns) == remaining {
				for _, cardName := range unknowns {
					player.Notes[oppIdx][cardName] = NoteHas
					player.AutoNotes[oppIdx][cardName] = true
					changed = true
				}
				// Those cards can't be held by other opponents
				for _, otherOpp := range opponents {
					if otherOpp == oppIdx {
						continue
					}
					if player.Notes[otherOpp] == nil {
						continue
					}
					for _, cardName := range unknowns {
						if player.Notes[otherOpp][cardName] != NoteHas {
							player.Notes[otherOpp][cardName] = NoteDoesntHave
							player.AutoNotes[otherOpp][cardName] = true
							changed = true
						}
					}
				}
			}
		}

		// Rule C: public constraint narrowing from card showings
		// If someone showed a card for a suggestion, and 2 of 3 suggested cards
		// are ruled out for the shower, the third must be Y.
		for _, h := range gs.History {
			if h.ShowerIndex < 0 || h.ShowerIndex == playerIdx {
				// Nobody showed, or we were the shower (we know our own hand)
				continue
			}
			if player.Notes[h.ShowerIndex] == nil {
				continue
			}

			suggestedCards := []string{
				h.Suggestion.Character.Name,
				h.Suggestion.Weapon.Name,
				h.Suggestion.Room.Name,
			}

			// Check which of the 3 suggested cards are ruled out for the shower
			var possibleCards []string
			for _, cardName := range suggestedCards {
				// A card is "ruled out" if it's in our hand or marked X
				if player.HasCard(cardName) {
					continue // we have it, so shower can't
				}
				mark := player.Notes[h.ShowerIndex][cardName]
				if mark == NoteDoesntHave {
					continue // already known they don't have it
				}
				if mark == NoteHas {
					// Already known they have it — this entry is fully resolved
					possibleCards = nil
					break
				}
				// mark is NoteUnknown — this card is still possible
				possibleCards = append(possibleCards, cardName)
			}

			// If exactly 1 card remains, it must be the one they showed
			if len(possibleCards) == 1 {
				cardName := possibleCards[0]
				player.Notes[h.ShowerIndex][cardName] = NoteHas
				player.AutoNotes[h.ShowerIndex][cardName] = true
				changed = true
				// That card can't be held by other opponents
				for _, otherOpp := range opponents {
					if otherOpp == h.ShowerIndex {
						continue
					}
					if player.Notes[otherOpp] == nil {
						continue
					}
					if player.Notes[otherOpp][cardName] != NoteHas {
						player.Notes[otherOpp][cardName] = NoteDoesntHave
						player.AutoNotes[otherOpp][cardName] = true
						changed = true
					}
				}
			}
		}

		// Rule D: if all cards in a category are accounted for except one,
		// that card must be the solution — mark X for all opponents.
		for _, categoryCards := range [][]Card{Characters, Weapons, Rooms} {
			var unaccounted []string
			for _, card := range categoryCards {
				if player.HasCard(card.Name) {
					continue // accounted: in our hand
				}
				hasOwner := false
				for _, oppIdx := range opponents {
					if player.Notes[oppIdx] != nil && player.Notes[oppIdx][card.Name] == NoteHas {
						hasOwner = true
						break
					}
				}
				if !hasOwner {
					unaccounted = append(unaccounted, card.Name)
				}
			}
			if len(unaccounted) == 1 {
				// This card must be the solution — no player has it
				cardName := unaccounted[0]
				for _, oppIdx := range opponents {
					if player.Notes[oppIdx] != nil && player.Notes[oppIdx][cardName] != NoteDoesntHave {
						player.Notes[oppIdx][cardName] = NoteDoesntHave
						player.AutoNotes[oppIdx][cardName] = true
						changed = true
					}
				}
			}
		}
	}
}
