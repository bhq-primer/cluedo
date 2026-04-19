package tui

import (
	"cluedo/game"
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func renderWelcome() string {
	title := `
   ██████╗██╗     ██╗   ██╗███████╗██████╗  ██████╗ 
  ██╔════╝██║     ██║   ██║██╔════╝██╔══██╗██╔═══██╗
  ██║     ██║     ██║   ██║█████╗  ██║  ██║██║   ██║
  ██║     ██║     ██║   ██║██╔══╝  ██║  ██║██║   ██║
  ╚██████╗███████╗╚██████╔╝███████╗██████╔╝╚██████╔╝
   ╚═════╝╚══════╝ ╚═════╝ ╚══════╝╚═════╝  ╚═════╝ `

	var sb strings.Builder
	sb.WriteString(errorStyle.Render(title))
	sb.WriteString("\n\n")
	sb.WriteString(subtitleStyle.Render("         A Terminal Murder Mystery"))
	sb.WriteString("\n\n")
	sb.WriteString(infoStyle.Render("              Press Enter to start"))
	sb.WriteString("\n")
	return sb.String()
}

func renderSetupHumans(numHumans int) string {
	var sb strings.Builder
	sb.WriteString(titleStyle.Render("-- Game Setup --"))
	sb.WriteString("\n\n")
	sb.WriteString("How many human players?\n\n")

	for i := 0; i <= 4; i++ {
		cursor := "  "
		style := menuItemStyle
		if i == numHumans {
			cursor = "> "
			style = menuSelectedStyle
		}
		label := fmt.Sprintf("%d human%s", i, pluralize(i))
		if i < 4 {
			label += fmt.Sprintf(", %d AI", 4-i)
		}
		sb.WriteString(style.Render(fmt.Sprintf("%s%s", cursor, label)))
		sb.WriteString("\n")
	}

	sb.WriteString("\n")
	sb.WriteString(infoStyle.Render("  Up/Down: select  |  Enter: confirm"))
	return sb.String()
}

func renderSetupModel(models []string, choice int) string {
	var sb strings.Builder
	sb.WriteString(titleStyle.Render("-- AI Model Selection --"))
	sb.WriteString("\n\n")
	sb.WriteString("Which Claude model should the AI players use?\n\n")

	for i, model := range models {
		cursor := "  "
		style := menuItemStyle
		if i == choice {
			cursor = "> "
			style = menuSelectedStyle
		}
		sb.WriteString(style.Render(fmt.Sprintf("%s%s", cursor, model)))
		sb.WriteString("\n")
	}

	sb.WriteString("\n")
	sb.WriteString(infoStyle.Render("  Up/Down: select  |  Enter: confirm"))
	return sb.String()
}

func renderDealing(gs *game.GameState) string {
	var sb strings.Builder
	sb.WriteString(titleStyle.Render("-- Cards Dealt --"))
	sb.WriteString("\n\n")
	sb.WriteString("The murder cards have been sealed in the envelope.\n")
	sb.WriteString("The remaining cards have been dealt.\n\n")

	sb.WriteString(subtitleStyle.Render("Players:"))
	sb.WriteString("\n")
	for i, p := range gs.Players {
		kind := "Human"
		if !p.IsHuman {
			kind = "AI"
		}
		sb.WriteString(fmt.Sprintf("  %d. %s (%s) - %d cards\n", i+1, p.Name, kind, len(p.Hand)))
	}

	sb.WriteString("\n")
	sb.WriteString(infoStyle.Render("  Press Enter to begin"))
	return sb.String()
}

func renderHandoff(name string) string {
	content := fmt.Sprintf(
		"\nPass the laptop to\n\n%s\n\nPress Enter when ready\n",
		highlightStyle.Render(name),
	)
	return "\n\n" + handoffBoxStyle.Render(content) + "\n"
}

func renderMenu(gs *game.GameState, cursor int) string {
	var sb strings.Builder
	p := gs.CurrentPlayer()

	sb.WriteString(titleStyle.Render(fmt.Sprintf("-- %s's Turn (You) (Round %d) --", p.Name, gs.Turn)))
	sb.WriteString("\n\n")
	sb.WriteString(turnOrderFull(gs))
	sb.WriteString("\n\n")

	items := []string{
		"[1] View my hand",
		"[2] View question history",
		"[3] View/edit my notes",
		"[4] Make a suggestion",
		"[5] Make an accusation",
	}

	for i, item := range items {
		prefix := "  "
		style := menuItemStyle
		if i == cursor {
			prefix = "> "
			style = menuSelectedStyle
		}
		sb.WriteString(style.Render(fmt.Sprintf("%s%s", prefix, item)))
		sb.WriteString("\n")
	}

	sb.WriteString("\n")
	sb.WriteString(infoStyle.Render("  Up/Down or 1-5: select  |  Enter: confirm"))
	return sb.String()
}

func renderHand(gs *game.GameState, playerIdx int) string {
	p := gs.Players[playerIdx]
	var sb strings.Builder

	sb.WriteString(titleStyle.Render(fmt.Sprintf("-- %s's Hand --", p.Name)))
	sb.WriteString("\n\n")

	// Group by type
	var characters, weapons, rooms []game.Card
	for _, c := range p.Hand {
		switch c.Type {
		case game.CharacterCard:
			characters = append(characters, c)
		case game.WeaponCard:
			weapons = append(weapons, c)
		case game.RoomCard:
			rooms = append(rooms, c)
		}
	}

	if len(characters) > 0 {
		sb.WriteString(cardCharacterStyle.Render("  Characters:"))
		sb.WriteString("\n")
		for _, c := range characters {
			sb.WriteString(fmt.Sprintf("    - %s\n", c.Name))
		}
	}
	if len(weapons) > 0 {
		sb.WriteString(cardWeaponStyle.Render("  Weapons:"))
		sb.WriteString("\n")
		for _, c := range weapons {
			sb.WriteString(fmt.Sprintf("    - %s\n", c.Name))
		}
	}
	if len(rooms) > 0 {
		sb.WriteString(cardRoomStyle.Render("  Rooms:"))
		sb.WriteString("\n")
		for _, c := range rooms {
			sb.WriteString(fmt.Sprintf("    - %s\n", c.Name))
		}
	}

	sb.WriteString("\n")
	sb.WriteString(infoStyle.Render("  Press Esc or Enter to go back"))
	return sb.String()
}

// newSinceTurn returns the turn number after which entries are "new" for this viewer.
// Entries with Turn > this value happened since the viewer's last suggestion.
// Returns 0 if the viewer hasn't made a suggestion yet (everything is new).
func newSinceTurn(gs *game.GameState, viewerIdx int) int {
	lastTurn := 0
	for _, h := range gs.History {
		if h.SuggesterIndex == viewerIdx {
			lastTurn = h.Turn
		}
	}
	return lastTurn
}

// annotateName appends "(You)" to a player name if it matches the viewer's name.
func annotateName(name string, gs *game.GameState, viewerIdx int) string {
	if name == gs.Players[viewerIdx].Name {
		return name + " (You)"
	}
	return name
}

// annotatePassedPlayers adds "(You)" to the viewer's name in a list of passed player names.
func annotatePassedPlayers(names []string, gs *game.GameState, viewerIdx int) []string {
	result := make([]string, len(names))
	for i, name := range names {
		result[i] = annotateName(name, gs, viewerIdx)
	}
	return result
}

func renderHistory(gs *game.GameState, viewerIdx int) string {
	var sb strings.Builder
	sb.WriteString(titleStyle.Render("-- Question History --"))
	sb.WriteString("\n\n")

	if len(gs.History) == 0 {
		sb.WriteString(dimStyle.Render("  No suggestions have been made yet."))
		sb.WriteString("\n")
	} else {
		threshold := newSinceTurn(gs, viewerIdx)
		separatorShown := false

		for _, h := range gs.History {
			// Insert separator before the first new entry
			if !separatorShown && threshold > 0 && h.Turn >= threshold {
				sb.WriteString(highlightStyle.Render("  ────────── NEW since your last turn ──────────"))
				sb.WriteString("\n\n")
				separatorShown = true
			}

			suggester := annotateName(h.SuggesterName, gs, viewerIdx)
			sb.WriteString(subtitleStyle.Render(fmt.Sprintf("  Turn %d: ", h.Turn)))
			sb.WriteString(fmt.Sprintf("%s suggested %s\n", suggester, h.Suggestion.String()))
			if len(h.PassedPlayers) > 0 {
				passed := annotatePassedPlayers(h.PassedPlayers, gs, viewerIdx)
				sb.WriteString(dimStyle.Render(fmt.Sprintf("    Passed: %s", joinStrings(passed))))
				sb.WriteString("\n")
			}
			if h.ShowerIndex >= 0 {
				shower := annotateName(h.ShowerName, gs, viewerIdx)
				sb.WriteString(successStyle.Render(fmt.Sprintf("    %s showed a card", shower)))
				// If this viewer was the one who asked, show which card
				if h.SuggesterIndex == viewerIdx && h.ShownCard != "" {
					sb.WriteString(highlightStyle.Render(fmt.Sprintf(" [%s]", h.ShownCard)))
				}
				sb.WriteString("\n")
			} else {
				sb.WriteString(errorStyle.Render("    Nobody could show a card!"))
				sb.WriteString("\n")
			}
			sb.WriteString("\n")
		}
	}

	sb.WriteString(infoStyle.Render("  Press Esc or Enter to go back"))
	return sb.String()
}

func renderPickList(title string, cards []game.Card, cursor int, notesPanel string, gs *game.GameState) string {
	var sb strings.Builder
	sb.WriteString(titleStyle.Render(fmt.Sprintf("-- %s --", title)))
	sb.WriteString("\n")
	sb.WriteString(dimStyle.Render(askingOrder(gs)))
	sb.WriteString("\n\n")

	for i, c := range cards {
		prefix := "  "
		style := menuItemStyle
		if i == cursor {
			prefix = "> "
			style = menuSelectedStyle
		}
		sb.WriteString(style.Render(fmt.Sprintf("%s%s", prefix, c.Name)))
		sb.WriteString("\n")
	}

	sb.WriteString("\n")
	sb.WriteString(infoStyle.Render("  Up/Down: select  |  j/k: scroll notes"))
	sb.WriteString("\n")
	sb.WriteString(infoStyle.Render("  Enter: confirm  |  Esc: back"))

	leftPanel := sb.String()

	if notesPanel != "" {
		return lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, "  "+dimStyle.Render("|")+"  ", notesPanel)
	}
	return leftPanel
}

func renderSuggestConfirm(s game.Suggestion, notesPanel string, gs *game.GameState) string {
	var sb strings.Builder
	sb.WriteString(titleStyle.Render("-- Confirm Suggestion --"))
	sb.WriteString("\n")
	sb.WriteString(dimStyle.Render(askingOrder(gs)))
	sb.WriteString("\n\n")
	sb.WriteString("  You are about to suggest:\n\n")
	sb.WriteString(fmt.Sprintf("    Character: %s\n", highlightStyle.Render(s.Character.Name)))
	sb.WriteString(fmt.Sprintf("    Weapon:    %s\n", highlightStyle.Render(s.Weapon.Name)))
	sb.WriteString(fmt.Sprintf("    Room:      %s\n", highlightStyle.Render(s.Room.Name)))
	sb.WriteString("\n")
	sb.WriteString("  \"It was ")
	sb.WriteString(highlightStyle.Render(s.Character.Name))
	sb.WriteString(" with the ")
	sb.WriteString(highlightStyle.Render(s.Weapon.Name))
	sb.WriteString(" in the ")
	sb.WriteString(highlightStyle.Render(s.Room.Name))
	sb.WriteString("!\"\n\n")
	sb.WriteString(infoStyle.Render("  Enter/Y: confirm  |  Esc/N: go back"))
	sb.WriteString("\n")
	sb.WriteString(infoStyle.Render("  j/k: scroll notes"))

	leftPanel := sb.String()

	if notesPanel != "" {
		return lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, "  "+dimStyle.Render("|")+"  ", notesPanel)
	}
	return leftPanel
}

func renderShowCardHandoff(name string, suggesterName string, suggestion game.Suggestion) string {
	content := fmt.Sprintf(
		"\n%s suggested:\n%s\n\nPass the laptop to\n\n%s\n\nPress Enter when ready\n",
		suggesterName,
		suggestion.String(),
		highlightStyle.Render(name),
	)
	return "\n\n" + handoffBoxStyle.Render(content) + "\n"
}

func renderShowCardPick(name string, suggesterName string, suggestion game.Suggestion, matches []game.Card, cursor int) string {
	var sb strings.Builder
	sb.WriteString(titleStyle.Render(fmt.Sprintf("-- %s: Show a Card --", name)))
	sb.WriteString("\n\n")
	sb.WriteString(fmt.Sprintf("  %s suggested: %s\n\n", suggesterName, suggestion.String()))
	sb.WriteString("  Choose one to show:\n\n")

	for i, c := range matches {
		prefix := "  "
		style := menuItemStyle
		if i == cursor {
			prefix = "> "
			style = menuSelectedStyle
		}
		sb.WriteString(style.Render(fmt.Sprintf("%s%s", prefix, c.Name)))
		sb.WriteString("\n")
	}

	sb.WriteString("\n")
	sb.WriteString(infoStyle.Render("  Up/Down: select  |  Enter: show this card"))
	return sb.String()
}

func renderShowCardNone(name string, suggesterName string, suggestion game.Suggestion) string {
	var sb strings.Builder
	sb.WriteString(titleStyle.Render(fmt.Sprintf("-- %s --", name)))
	sb.WriteString("\n\n")
	sb.WriteString(fmt.Sprintf("  %s suggested: %s\n\n", suggesterName, suggestion.String()))
	sb.WriteString(dimStyle.Render("  You have none of these cards. Passing to next player."))
	sb.WriteString("\n\n")
	sb.WriteString(infoStyle.Render("  Press Enter to continue"))
	return sb.String()
}

func renderPendingReveal(playerName string, pr *PendingReveal) string {
	var sb strings.Builder
	sb.WriteString(titleStyle.Render(fmt.Sprintf("-- %s: Last Suggestion Result --", playerName)))
	sb.WriteString("\n\n")
	sb.WriteString(fmt.Sprintf("  Your suggestion: %s\n\n", pr.Suggestion.String()))

	if pr.NobodyShowed {
		sb.WriteString(errorStyle.Render("  Nobody could show a card!"))
	} else {
		sb.WriteString(fmt.Sprintf("  %s showed you:\n\n", subtitleStyle.Render(pr.ShowerName)))
		sb.WriteString(fmt.Sprintf("      %s", highlightStyle.Render(pr.CardName)))
	}

	sb.WriteString("\n\n")
	sb.WriteString(infoStyle.Render("  Press Enter to continue to your turn"))
	return sb.String()
}

func renderAccuseConfirm(s game.Suggestion, notesPanel string, gs *game.GameState) string {
	var sb strings.Builder
	sb.WriteString(errorStyle.Render("-- !! FINAL ACCUSATION !! --"))
	sb.WriteString("\n")
	sb.WriteString(dimStyle.Render(askingOrder(gs)))
	sb.WriteString("\n\n")
	sb.WriteString("  You are about to make a FINAL ACCUSATION:\n\n")
	sb.WriteString(fmt.Sprintf("    Character: %s\n", highlightStyle.Render(s.Character.Name)))
	sb.WriteString(fmt.Sprintf("    Weapon:    %s\n", highlightStyle.Render(s.Weapon.Name)))
	sb.WriteString(fmt.Sprintf("    Room:      %s\n", highlightStyle.Render(s.Room.Name)))
	sb.WriteString("\n")
	sb.WriteString(errorStyle.Render("  WARNING: If you are wrong, the game is over!"))
	sb.WriteString("\n\n")
	sb.WriteString(infoStyle.Render("  Enter/Y: accuse  |  Esc/N: go back"))
	sb.WriteString("\n")
	sb.WriteString(infoStyle.Render("  j/k: scroll notes"))

	leftPanel := sb.String()

	if notesPanel != "" {
		return lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, "  "+dimStyle.Render("|")+"  ", notesPanel)
	}
	return leftPanel
}

func renderGameOver(gs *game.GameState) string {
	var sb strings.Builder

	if gs.Winner >= 0 {
		sb.WriteString(successStyle.Render("-- CONGRATULATIONS! --"))
		sb.WriteString("\n\n")
		sb.WriteString(successStyle.Render(fmt.Sprintf("  %s wins!", gs.Players[gs.Winner].Name)))
	} else {
		sb.WriteString(errorStyle.Render("-- GAME OVER --"))
	}

	sb.WriteString("\n\n")
	sb.WriteString(fmt.Sprintf("  %s\n", gs.Message))
	sb.WriteString("\n\n")

	sb.WriteString(subtitleStyle.Render("  The solution was:"))
	sb.WriteString("\n")
	sb.WriteString(fmt.Sprintf("    Character: %s\n", highlightStyle.Render(gs.Solution.Character.Name)))
	sb.WriteString(fmt.Sprintf("    Weapon:    %s\n", highlightStyle.Render(gs.Solution.Weapon.Name)))
	sb.WriteString(fmt.Sprintf("    Room:      %s\n", highlightStyle.Render(gs.Solution.Room.Name)))

	sb.WriteString("\n")
	sb.WriteString(infoStyle.Render("  Press Enter or Q to quit"))
	return sb.String()
}

// renderHistoryLog renders the game history formatted with 5-space indentation
// (aligned with the spinner prefix).
// viewerIdx: the player viewing the screen (-1 for public/no specific viewer)
// showPrivate: if true, show which card was shown to the viewer (e.g., "[Candlestick]")
// showNewSeparator: if true, show the "NEW since your last turn" separator
func renderHistoryLog(gs *game.GameState, viewerIdx int, showPrivate bool, showNewSeparator bool) []string {
	var lines []string

	if showNewSeparator && viewerIdx >= 0 {
		threshold := newSinceTurn(gs, viewerIdx)
		separatorShown := false
		for _, h := range gs.History {
			if !separatorShown && threshold > 0 && h.Turn >= threshold {
				lines = append(lines, highlightStyle.Render("     ── NEW since your last turn ──"))
				lines = append(lines, "")
				separatorShown = true
			}
			lines = append(lines, renderHistoryEntry(gs, h, viewerIdx, showPrivate)...)
		}
	} else {
		for _, h := range gs.History {
			lines = append(lines, renderHistoryEntry(gs, h, viewerIdx, showPrivate)...)
		}
	}

	return lines
}

// renderHistoryEntry renders a single history entry as formatted log lines.
func renderHistoryEntry(gs *game.GameState, h game.HistoryEntry, viewerIdx int, showPrivate bool) []string {
	var lines []string

	suggester := h.SuggesterName
	if viewerIdx >= 0 {
		suggester = annotateName(suggester, gs, viewerIdx)
	}
	lines = append(lines, fmt.Sprintf("     %s suggested: %s", suggester, h.Suggestion.String()))

	if len(h.PassedPlayers) > 0 {
		passed := h.PassedPlayers
		if viewerIdx >= 0 {
			passed = annotatePassedPlayers(passed, gs, viewerIdx)
		}
		lines = append(lines, dimStyle.Render(fmt.Sprintf("       Passed: %s", joinStrings(passed))))
	}

	if h.ShowerIndex >= 0 {
		shower := h.ShowerName
		if viewerIdx >= 0 {
			shower = annotateName(shower, gs, viewerIdx)
		}
		showLine := successStyle.Render(fmt.Sprintf("       %s showed a card", shower))
		if showPrivate && viewerIdx >= 0 && h.SuggesterIndex == viewerIdx && h.ShownCard != "" {
			showLine += highlightStyle.Render(fmt.Sprintf(" [%s]", h.ShownCard))
		}
		lines = append(lines, showLine)
	} else {
		lines = append(lines, errorStyle.Render("       Nobody could show a card!"))
	}

	lines = append(lines, "") // blank line between entries
	return lines
}

func renderAIBatch(gs *game.GameState, currentAIName string, spinnerView string, viewportHeight int) string {
	if viewportHeight <= 0 {
		viewportHeight = 40 // sensible default
	}

	lines := renderHistoryLog(gs, -1, false, false)

	// Overhead: turn order bar (1) + blank after bar (1) + possible "earlier turns" (1)
	// + spinner (1) + padding for trailing blank lines (1) = 5
	available := viewportHeight - 5
	if available < 5 {
		available = 5
	}
	truncated := false
	startIdx := 0
	if len(lines) > available {
		startIdx = len(lines) - available
		truncated = true
	}
	if startIdx < 0 {
		startIdx = 0
	}

	var sb strings.Builder
	sb.WriteString(renderTurnOrderBar(gs))
	sb.WriteString("\n\n")

	if truncated {
		sb.WriteString(dimStyle.Render("     ... (earlier turns) ..."))
		sb.WriteString("\n")
	}

	for i := startIdx; i < len(lines); i++ {
		sb.WriteString(lines[i])
		sb.WriteString("\n")
	}

	// Show current AI thinking with spinner (aligned: "  X Name...")
	sb.WriteString(fmt.Sprintf("  %s %s is deciding what to suggest...\n", spinnerView, currentAIName))

	return sb.String()
}

func renderAILog(gs *game.GameState, pendingMsg string, scrollOffset int, terminalHeight int) string {
	if terminalHeight <= 0 {
		terminalHeight = 40
	}

	// Public view — no private info, no NEW separator, no "(You)"
	lines := renderHistoryLog(gs, -1, false, false)

	// Add pending message if any
	if pendingMsg != "" {
		lines = append(lines, pendingMsg)
	}

	var sb strings.Builder
	sb.WriteString(renderTurnOrderBar(gs))
	sb.WriteString("\n\n")

	if len(lines) == 0 {
		sb.WriteString(dimStyle.Render("     Nothing happened."))
		sb.WriteString("\n")
	} else {
		// Fixed overhead: turn order bar (1) + blank (1) + blank before hints (1) + hints (1) = 4
		// Possible scroll indicators add 1 each (up to 2 more)
		available := terminalHeight - 6
		if available < 5 {
			available = 5
		}

		// Apply scroll
		if scrollOffset < 0 {
			scrollOffset = 0
		}
		maxScroll := len(lines) - available
		if maxScroll < 0 {
			maxScroll = 0
		}
		if scrollOffset > maxScroll {
			scrollOffset = maxScroll
		}

		endIdx := scrollOffset + available
		if endIdx > len(lines) {
			endIdx = len(lines)
		}

		if scrollOffset > 0 {
			sb.WriteString(dimStyle.Render("     ... (scroll up with k) ..."))
			sb.WriteString("\n")
		}

		for i := scrollOffset; i < endIdx; i++ {
			sb.WriteString(lines[i])
			sb.WriteString("\n")
		}

		if endIdx < len(lines) {
			sb.WriteString(dimStyle.Render("     ... (scroll down with j) ..."))
			sb.WriteString("\n")
		}
	}

	sb.WriteString("\n")
	sb.WriteString(infoStyle.Render("  Press Enter to continue  |  j/k: scroll  |  g/G: top/bottom"))
	return sb.String()
}

func pluralize(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

func renderPINSetupAsk(name string) string {
	var sb strings.Builder
	sb.WriteString(titleStyle.Render(fmt.Sprintf("-- %s: PIN Setup --", name)))
	sb.WriteString("\n\n")
	sb.WriteString("  Would you like to set up a 4-digit PIN\n")
	sb.WriteString("  to protect your information?\n\n")
	sb.WriteString("  Other players will not be able to see\n")
	sb.WriteString("  your hand or notes without your PIN.\n\n")
	sb.WriteString(infoStyle.Render("  Y: yes  |  N: no"))
	return sb.String()
}

func renderPINEntry(title string, prompt string, pinInput string, errMsg string) string {
	var sb strings.Builder
	sb.WriteString(titleStyle.Render(fmt.Sprintf("-- %s --", title)))
	sb.WriteString("\n\n")

	if errMsg != "" {
		sb.WriteString(errorStyle.Render(fmt.Sprintf("  %s", errMsg)))
		sb.WriteString("\n\n")
	}

	sb.WriteString(fmt.Sprintf("  %s\n\n      ", prompt))

	// Render PIN dots and underscores
	for i := 0; i < 4; i++ {
		if i < len(pinInput) {
			sb.WriteString(highlightStyle.Render(" * "))
		} else {
			sb.WriteString(dimStyle.Render(" _ "))
		}
	}

	sb.WriteString("\n\n")
	sb.WriteString(infoStyle.Render("  Type 4 digits  |  Backspace: delete  |  Enter: confirm"))
	if prompt != "Enter your PIN:" {
		sb.WriteString("\n")
		sb.WriteString(infoStyle.Render("  Esc: skip PIN setup"))
	}
	return sb.String()
}

// renderTurnOrderBar returns a compact progress bar of player names in fixed order.
// The current player is highlighted, others are dimmed.
func renderTurnOrderBar(gs *game.GameState) string {
	var names []string
	for i := 0; i < 4; i++ {
		name := gs.Players[i].Name
		if i == gs.Current {
			name = highlightStyle.Render(name)
		} else {
			name = dimStyle.Render(name)
		}
		names = append(names, name)
	}
	return "  " + strings.Join(names, dimStyle.Render(" -> "))
}

// turnOrderFull returns the full turn order string for the menu, e.g.:
// "Turn order: Prof. Plum -> Mrs. Peacock -> Col. Mustard -> Mrs. White"
func turnOrderFull(gs *game.GameState) string {
	var names []string
	for i := 0; i < 4; i++ {
		idx := (gs.Current + i) % 4
		name := gs.Players[idx].Name
		if !gs.Players[idx].IsHuman {
			name += " (AI)"
		}
		if i == 0 {
			name += " (You)"
			name = highlightStyle.Render(name)
		}
		names = append(names, name)
	}
	return "  Turn order: " + strings.Join(names, " -> ")
}

// askingOrder returns the compact asking order string, e.g.:
// "Asking: Mrs. Peacock -> Col. Mustard -> Mrs. White"
func askingOrder(gs *game.GameState) string {
	var names []string
	for i := 1; i <= 3; i++ {
		idx := (gs.Current + i) % 4
		name := gs.Players[idx].Name
		if !gs.Players[idx].IsHuman {
			name += " (AI)"
		}
		names = append(names, name)
	}
	return "  Asking: " + strings.Join(names, " -> ")
}

// renderCompactHistory renders a scrollable read-only history panel for side-by-side display.
func renderCompactHistory(gs *game.GameState, viewerIdx int, scrollOffset int, viewportHeight int, isActive bool) string {
	var sb strings.Builder

	title := "Question History"
	if isActive {
		sb.WriteString(subtitleStyle.Render(title))
	} else {
		sb.WriteString(dimStyle.Render(title))
	}
	sb.WriteString("\n\n")

	if len(gs.History) == 0 {
		sb.WriteString(dimStyle.Render("  No suggestions yet."))
		sb.WriteString("\n")
		return sb.String()
	}

	// Build all lines
	threshold := newSinceTurn(gs, viewerIdx)
	separatorInserted := false
	var lines []string

	for _, h := range gs.History {
		// Insert separator before the first new entry
		if !separatorInserted && threshold > 0 && h.Turn >= threshold {
			lines = append(lines, highlightStyle.Render("  ── NEW ──"))
			lines = append(lines, "")
			separatorInserted = true
		}

		suggester := annotateName(h.SuggesterName, gs, viewerIdx)
		lines = append(lines, fmt.Sprintf("  Turn %d: %s", h.Turn, suggester))
		lines = append(lines, fmt.Sprintf("  suggested %s", h.Suggestion.String()))
		if len(h.PassedPlayers) > 0 {
			passed := annotatePassedPlayers(h.PassedPlayers, gs, viewerIdx)
			lines = append(lines, dimStyle.Render(fmt.Sprintf("    Passed: %s", joinStrings(passed))))
		}
		if h.ShowerIndex >= 0 {
			shower := annotateName(h.ShowerName, gs, viewerIdx)
			showLine := successStyle.Render(fmt.Sprintf("    %s showed a card", shower))
			if h.SuggesterIndex == viewerIdx && h.ShownCard != "" {
				showLine += highlightStyle.Render(fmt.Sprintf(" [%s]", h.ShownCard))
			}
			lines = append(lines, showLine)
		} else {
			lines = append(lines, errorStyle.Render("    Nobody could show a card!"))
		}
		lines = append(lines, "") // blank line between entries
	}

	// Apply scroll offset
	if scrollOffset < 0 {
		scrollOffset = 0
	}
	if len(lines) > 0 && scrollOffset >= len(lines) {
		scrollOffset = len(lines) - 1
	}

	endIdx := len(lines)
	if viewportHeight > 0 && scrollOffset+viewportHeight < endIdx {
		endIdx = scrollOffset + viewportHeight
	}

	if scrollOffset > 0 {
		sb.WriteString(dimStyle.Render("  ... (scroll up) ..."))
		sb.WriteString("\n")
	}

	for i := scrollOffset; i < endIdx; i++ {
		sb.WriteString(lines[i])
		sb.WriteString("\n")
	}

	if endIdx < len(lines) {
		sb.WriteString(dimStyle.Render("  ... (scroll down) ..."))
		sb.WriteString("\n")
	}

	return sb.String()
}
