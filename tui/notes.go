package tui

import (
	"cluedo/game"
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// NotesGrid handles the interactive notes editing for a human player.
type NotesGrid struct {
	PlayerIndex int         // The player who owns these notes
	CursorRow   int         // Current row (card index)
	CursorCol   int         // Current column (opponent index)
	Opponents   []int       // Indices of the 3 opponents
	Cards       []game.Card // All 21 cards in display order
}

// NewNotesGrid creates a notes grid for a given player.
func NewNotesGrid(playerIndex int) *NotesGrid {
	opponents := make([]int, 0, 3)
	for i := 0; i < 4; i++ {
		if i != playerIndex {
			opponents = append(opponents, i)
		}
	}

	cards := game.AllCards()

	return &NotesGrid{
		PlayerIndex: playerIndex,
		CursorRow:   0,
		CursorCol:   0,
		Opponents:   opponents,
		Cards:       cards,
	}
}

// Toggle cycles the note mark at the current cursor position.
// Does nothing if the cell is not editable (in hand, or auto-filled).
func (ng *NotesGrid) Toggle(gs *game.GameState) {
	cardName := ng.Cards[ng.CursorRow].Name
	player := gs.Players[ng.PlayerIndex]

	// Cards in our hand are auto-X for all opponents — not editable
	if player.HasCard(cardName) {
		return
	}

	opponentIdx := ng.Opponents[ng.CursorCol]

	// Auto-filled cells are not editable
	if player.AutoNotes[opponentIdx] != nil && player.AutoNotes[opponentIdx][cardName] {
		return
	}

	current := player.Notes[opponentIdx][cardName]
	player.Notes[opponentIdx][cardName] = current.Next()
}

// MoveUp moves cursor up, skipping category headers.
func (ng *NotesGrid) MoveUp() {
	if ng.CursorRow > 0 {
		ng.CursorRow--
	}
}

// MoveDown moves cursor down.
func (ng *NotesGrid) MoveDown() {
	if ng.CursorRow < len(ng.Cards)-1 {
		ng.CursorRow++
	}
}

// MoveLeft moves cursor left.
func (ng *NotesGrid) MoveLeft() {
	if ng.CursorCol > 0 {
		ng.CursorCol--
	}
}

// MoveRight moves cursor right.
func (ng *NotesGrid) MoveRight() {
	if ng.CursorCol < len(ng.Opponents)-1 {
		ng.CursorCol++
	}
}

// CardStatus represents the deduction status of a card.
type CardStatus int

const (
	CardUnknown  CardStatus = iota // Not enough info
	CardRuledOut                   // Someone has it (you or an opponent)
	CardSuspect                    // Nobody has it — prime suspect for the solution
)

// deduceCardStatus determines the status of a card based on the player's hand and notes.
func deduceCardStatus(player *game.Player, cardName string, opponents []int) CardStatus {
	// If the card is in the player's own hand, it's ruled out
	if player.HasCard(cardName) {
		return CardRuledOut
	}

	// If any opponent is marked as having it (Y), it's ruled out
	allMarkedX := true
	for _, oppIdx := range opponents {
		mark := player.Notes[oppIdx][cardName]
		if mark == game.NoteHas {
			return CardRuledOut
		}
		if mark != game.NoteDoesntHave {
			allMarkedX = false
		}
	}

	// If ALL opponents are marked X and you don't have it — suspect
	if allMarkedX {
		return CardSuspect
	}

	return CardUnknown
}

// styleCardName applies the appropriate style to a card name based on its deduction status.
func styleCardName(formatted string, status CardStatus) string {
	switch status {
	case CardRuledOut:
		return cardRuledOutStyle.Render(formatted)
	case CardSuspect:
		return cardSuspectStyle.Render(formatted)
	default:
		return formatted
	}
}

// RenderCompactNotes renders a read-only, scrollable view of the notes for side-by-side display.
// scrollOffset controls which row is at the top of the visible window.
// viewportHeight controls how many card rows are visible (0 = show all).
// filterType, if non-nil, restricts the view to only cards of that type.
func RenderCompactNotes(gs *game.GameState, playerIndex int, scrollOffset int, viewportHeight int, filterType *game.CardType) string {
	player := gs.Players[playerIndex]

	opponents := make([]int, 0, 3)
	for i := 0; i < 4; i++ {
		if i != playerIndex {
			opponents = append(opponents, i)
		}
	}

	// Filter cards if a type filter is provided
	allCards := game.AllCards()
	var cards []game.Card
	if filterType != nil {
		for _, c := range allCards {
			if c.Type == *filterType {
				cards = append(cards, c)
			}
		}
	} else {
		cards = allCards
	}

	var sb strings.Builder

	sb.WriteString(subtitleStyle.Render("Your Notes"))
	sb.WriteString("\n\n")

	// Column headers: You + 3 opponents
	headerParts := []string{fmt.Sprintf("%-16s", "")}
	// "You" column
	headerParts = append(headerParts, highlightStyle.Render(fmt.Sprintf(" %-10s", "You")))
	// Opponent columns
	for _, oppIdx := range opponents {
		name := gs.Players[oppIdx].Name
		if len(name) > 10 {
			name = name[:10]
		}
		header := fmt.Sprintf(" %-10s", name)
		headerParts = append(headerParts, dimStyle.Render(header))
	}
	sb.WriteString(strings.Join(headerParts, " "))
	sb.WriteString("\n")
	sb.WriteString(strings.Repeat("-", 16+4*11+4))
	sb.WriteString("\n")

	// Build all lines first, then slice by scroll offset
	type noteLine struct {
		text  string
		isSep bool
	}
	var lines []noteLine

	lastType := game.CardType(-1)
	firstCategory := true
	for _, card := range cards {
		// Category separator
		if card.Type != lastType {
			lastType = card.Type
			label := ""
			switch card.Type {
			case game.CharacterCard:
				label = cardCharacterStyle.Render("CHARACTERS")
			case game.WeaponCard:
				label = cardWeaponStyle.Render("WEAPONS")
			case game.RoomCard:
				label = cardRoomStyle.Render("ROOMS")
			}
			sep := ""
			if !firstCategory {
				sep = "\n"
			}
			firstCategory = false
			sep += fmt.Sprintf("%-16s", label)
			lines = append(lines, noteLine{text: sep, isSep: true})
		}

		// Card row
		cardName := card.Name
		if len(cardName) > 14 {
			cardName = cardName[:14]
		}

		inHand := player.HasCard(card.Name)
		status := deduceCardStatus(player, card.Name, opponents)
		nameStr := fmt.Sprintf("  %-14s", cardName)
		nameStr = styleCardName(nameStr, status)

		var rowSB strings.Builder
		rowSB.WriteString(nameStr)

		// "You" column
		if inHand {
			rowSB.WriteString(" ")
			rowSB.WriteString(noteHasStyle.Render(fmt.Sprintf("     %s     ", "Y")))
		} else {
			rowSB.WriteString(" ")
			rowSB.WriteString(noteNotHasStyle.Render(fmt.Sprintf("     %s     ", "X")))
		}

		// Opponent columns
		for _, oppIdx := range opponents {
			var mark game.NoteMark
			if inHand {
				mark = game.NoteDoesntHave // Auto-X for cards in our hand
			} else {
				mark = player.Notes[oppIdx][card.Name]
			}
			cellStr := ""
			switch mark {
			case game.NoteHas:
				cellStr = noteHasStyle.Render(fmt.Sprintf("     %s     ", "Y"))
			case game.NoteDoesntHave:
				cellStr = noteNotHasStyle.Render(fmt.Sprintf("     %s     ", "X"))
			default:
				cellStr = noteUnknownStyle.Render(fmt.Sprintf("     %s     ", "?"))
			}
			rowSB.WriteString(" ")
			rowSB.WriteString(cellStr)
		}
		lines = append(lines, noteLine{text: rowSB.String(), isSep: false})
	}

	// Apply scroll offset
	if scrollOffset < 0 {
		scrollOffset = 0
	}
	if len(lines) > 0 && scrollOffset >= len(lines) {
		scrollOffset = len(lines) - 1
	}

	// Determine visible range
	endIdx := len(lines)
	if viewportHeight > 0 && scrollOffset+viewportHeight < endIdx {
		endIdx = scrollOffset + viewportHeight
	}

	// Show scroll indicator at top if scrolled down
	if scrollOffset > 0 {
		sb.WriteString(dimStyle.Render("  ... (j/k to scroll) ..."))
		sb.WriteString("\n")
	}

	for i := scrollOffset; i < endIdx; i++ {
		sb.WriteString(lines[i].text)
		sb.WriteString("\n")
	}

	// Show scroll indicator at bottom if more content below
	if endIdx < len(lines) {
		sb.WriteString(dimStyle.Render("  ... (j/k to scroll) ..."))
		sb.WriteString("\n")
	}

	return sb.String()
}

// MaxNotesScroll returns the maximum scroll offset for the compact notes view.
// filterType, if non-nil, calculates based on only that card type.
func MaxNotesScroll(viewportHeight int, filterType *game.CardType) int {
	totalLines := 24 // 21 cards + 3 category headers
	if filterType != nil {
		switch *filterType {
		case game.CharacterCard:
			totalLines = 7 // 6 cards + 1 header
		case game.WeaponCard:
			totalLines = 7 // 6 cards + 1 header
		case game.RoomCard:
			totalLines = 10 // 9 cards + 1 header
		}
	}
	if viewportHeight <= 0 || totalLines <= viewportHeight {
		return 0
	}
	return totalLines - viewportHeight
}

// Render renders the notes grid with a history panel on the right.
// isActive indicates whether the notes grid pane has focus.
// historyPanel is the rendered history string to show on the right.
func (ng *NotesGrid) Render(gs *game.GameState, isActive bool, historyPanel string) string {
	player := gs.Players[ng.PlayerIndex]
	var sb strings.Builder

	// Title — styled based on active state
	title := fmt.Sprintf("-- %s's Notes --", player.Name)
	if isActive {
		sb.WriteString(titleStyle.Render(title))
	} else {
		sb.WriteString(dimStyle.Render(title))
	}
	sb.WriteString("\n\n")

	// Column headers: You + 3 opponents
	headerParts := []string{fmt.Sprintf("%-18s", "")}
	// "You" column header
	youHeader := fmt.Sprintf(" %-12s ", "You")
	youHeader = highlightStyle.Render(youHeader)
	headerParts = append(headerParts, youHeader)
	// Opponent column headers
	for i, oppIdx := range ng.Opponents {
		name := gs.Players[oppIdx].Name
		if len(name) > 12 {
			name = name[:12]
		}
		header := fmt.Sprintf(" %-12s ", name)
		if isActive && i == ng.CursorCol {
			header = noteHeaderStyle.Render(header)
		} else {
			header = dimStyle.Render(header)
		}
		headerParts = append(headerParts, header)
	}
	sb.WriteString(strings.Join(headerParts, "|"))
	sb.WriteString("\n")
	sb.WriteString(strings.Repeat("-", 18+4*14+4))
	sb.WriteString("\n")

	// Group cards by type
	lastType := game.CardType(-1)
	cardRow := 0
	for i, card := range ng.Cards {
		// Category separator
		if card.Type != lastType {
			lastType = card.Type
			label := ""
			switch card.Type {
			case game.CharacterCard:
				label = cardCharacterStyle.Render("CHARACTERS")
			case game.WeaponCard:
				label = cardWeaponStyle.Render("WEAPONS")
			case game.RoomCard:
				label = cardRoomStyle.Render("ROOMS")
			}
			if i > 0 {
				sb.WriteString("\n")
			}
			sb.WriteString(fmt.Sprintf("%-18s", label))
			sb.WriteString("|")
			sb.WriteString(strings.Repeat(" ", 4*14+3))
			sb.WriteString("\n")
		}

		// Card name
		cardName := card.Name
		if len(cardName) > 16 {
			cardName = cardName[:16]
		}

		// Check if this card is in the player's hand
		inHand := player.HasCard(card.Name)
		status := deduceCardStatus(player, card.Name, ng.Opponents)
		nameStr := fmt.Sprintf("  %-16s", cardName)
		nameStr = styleCardName(nameStr, status)
		sb.WriteString(nameStr)

		// "You" column: Y if in hand, X if not
		youCell := fmt.Sprintf("      %s       ", "X")
		if inHand {
			youCell = fmt.Sprintf("      %s       ", "Y")
			youCell = noteHasStyle.Render(youCell)
		} else {
			youCell = noteNotHasStyle.Render(youCell)
		}
		sb.WriteString("|")
		sb.WriteString(youCell)

		// Opponent note cells
		for col, oppIdx := range ng.Opponents {
			var mark game.NoteMark
			if inHand {
				mark = game.NoteDoesntHave // Auto-X for cards in our hand
			} else {
				mark = player.Notes[oppIdx][card.Name]
			}

			cellStr := ""
			switch mark {
			case game.NoteHas:
				cellStr = "Y"
			case game.NoteDoesntHave:
				cellStr = "X"
			default:
				cellStr = "?"
			}

			cell := fmt.Sprintf("      %s       ", cellStr)

			isCursor := isActive && ng.CursorRow == cardRow && ng.CursorCol == col
			if isCursor {
				cell = noteCursorStyle.Render(cell)
			} else {
				switch mark {
				case game.NoteHas:
					cell = noteHasStyle.Render(cell)
				case game.NoteDoesntHave:
					cell = noteNotHasStyle.Render(cell)
				default:
					cell = noteUnknownStyle.Render(cell)
				}
			}
			sb.WriteString("|")
			sb.WriteString(cell)
		}
		sb.WriteString("\n")
		cardRow++
	}

	sb.WriteString("\n")
	sb.WriteString(infoStyle.Render("  Arrows: navigate  |  Enter/Space: toggle  |  Tab: switch pane  |  Esc: back"))

	leftPanel := sb.String()

	if historyPanel != "" {
		return lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, "  "+dimStyle.Render("|")+"  ", historyPanel)
	}
	return leftPanel
}
