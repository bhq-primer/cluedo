package game

import (
	"math/rand"
)

type CardType int

const (
	CharacterCard CardType = iota
	WeaponCard
	RoomCard
)

type Card struct {
	Name string
	Type CardType
}

func (c Card) String() string {
	return c.Name
}

func (t CardType) String() string {
	switch t {
	case CharacterCard:
		return "Character"
	case WeaponCard:
		return "Weapon"
	case RoomCard:
		return "Room"
	default:
		return "Unknown"
	}
}

var Characters = []Card{
	{Name: "Miss Scarlet", Type: CharacterCard},
	{Name: "Col. Mustard", Type: CharacterCard},
	{Name: "Mrs. White", Type: CharacterCard},
	{Name: "Rev. Green", Type: CharacterCard},
	{Name: "Mrs. Peacock", Type: CharacterCard},
	{Name: "Prof. Plum", Type: CharacterCard},
}

var Weapons = []Card{
	{Name: "Candlestick", Type: WeaponCard},
	{Name: "Knife", Type: WeaponCard},
	{Name: "Lead Pipe", Type: WeaponCard},
	{Name: "Revolver", Type: WeaponCard},
	{Name: "Rope", Type: WeaponCard},
	{Name: "Wrench", Type: WeaponCard},
}

var Rooms = []Card{
	{Name: "Kitchen", Type: RoomCard},
	{Name: "Ballroom", Type: RoomCard},
	{Name: "Conservatory", Type: RoomCard},
	{Name: "Billiard Room", Type: RoomCard},
	{Name: "Library", Type: RoomCard},
	{Name: "Study", Type: RoomCard},
	{Name: "Hall", Type: RoomCard},
	{Name: "Lounge", Type: RoomCard},
	{Name: "Dining Room", Type: RoomCard},
}

// AllCards returns a new slice containing all 21 cards.
func AllCards() []Card {
	all := make([]Card, 0, 21)
	all = append(all, Characters...)
	all = append(all, Weapons...)
	all = append(all, Rooms...)
	return all
}

// Solution holds the three cards that form the murder solution.
type Solution struct {
	Character Card
	Weapon    Card
	Room      Card
}

// DealResult holds the outcome of dealing cards.
type DealResult struct {
	Solution    Solution
	PlayerHands [4][]Card
}

// Deal picks a random solution and deals the remaining cards to 4 players.
func Deal() DealResult {
	// Pick one random card from each category for the solution
	charIdx := rand.Intn(len(Characters))
	weapIdx := rand.Intn(len(Weapons))
	roomIdx := rand.Intn(len(Rooms))

	solution := Solution{
		Character: Characters[charIdx],
		Weapon:    Weapons[weapIdx],
		Room:      Rooms[roomIdx],
	}

	// Collect remaining cards
	remaining := make([]Card, 0, 18)
	for i, c := range Characters {
		if i != charIdx {
			remaining = append(remaining, c)
		}
	}
	for i, w := range Weapons {
		if i != weapIdx {
			remaining = append(remaining, w)
		}
	}
	for i, r := range Rooms {
		if i != roomIdx {
			remaining = append(remaining, r)
		}
	}

	// Shuffle remaining cards
	rand.Shuffle(len(remaining), func(i, j int) {
		remaining[i], remaining[j] = remaining[j], remaining[i]
	})

	// Deal to 4 players (18 cards: some get 5, some get 4)
	var hands [4][]Card
	for i := range hands {
		hands[i] = make([]Card, 0, 5)
	}
	for i, card := range remaining {
		hands[i%4] = append(hands[i%4], card)
	}

	return DealResult{
		Solution:    solution,
		PlayerHands: hands,
	}
}

// PickPlayerCharacters randomly picks 4 characters from the 6 available.
func PickPlayerCharacters() []string {
	indices := rand.Perm(len(Characters))
	names := make([]string, 4)
	for i := 0; i < 4; i++ {
		names[i] = Characters[indices[i]].Name
	}
	return names
}
