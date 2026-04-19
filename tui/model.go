package tui

import (
	"cluedo/ai"
	"cluedo/game"
	"fmt"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
)

// Phase represents the current screen/phase of the TUI.
type Phase int

const (
	PhaseWelcome Phase = iota
	PhaseSetupHumans
	PhaseSetupModel
	PhaseDealing
	PhaseHandoff
	PhaseMenu
	PhaseViewHand
	PhaseViewHistory
	PhaseEditNotes
	PhaseSuggestCharacter
	PhaseSuggestWeapon
	PhaseSuggestRoom
	PhaseSuggestConfirm
	PhaseShowCardHandoff
	PhaseShowCardPick
	PhaseShowCardNone
	PhaseShowPendingReveal // Show the result of your last suggestion at the start of your turn
	PhaseAccuseCharacter
	PhaseAccuseWeapon
	PhaseAccuseRoom
	PhaseAccuseConfirm
	PhaseGameOver
	PhaseAIBatch // AI turns resolving with running log + spinner
	PhaseAILog   // Final log screen after all consecutive AI turns
	PhasePINSetupAsk
	PhasePINSetupEntry
	PhasePINSetupConfirm
	PhasePINCheck
)

// PendingReveal stores the result of a suggestion to show the player at the start of their next turn.
type PendingReveal struct {
	Suggestion   game.Suggestion
	ShowerName   string // Who showed the card (empty if nobody)
	CardName     string // Which card was shown (empty if nobody)
	NobodyShowed bool
}

// AIResultMsg is sent when an AI finishes thinking.
type AIResultMsg struct {
	Response *ai.SuggestionResponse
	Err      error
}

// PINNextAction determines what to do after a successful PIN check.
type PINNextAction int

const (
	PINNextTurn     PINNextAction = iota // Proceed to pending reveal / menu
	PINNextShowCard                      // Proceed to show card pick
)

// AILogNextAction determines what to do after the user presses Enter on the AI log screen.
type AILogNextAction int

const (
	AILogNextTurn     AILogNextAction = iota // Proceed to human turn
	AILogNextShowCard                        // Proceed to show card pick
	AILogNextQuit                            // Quit the game (AI error)
)

// Model is the main Bubble Tea model.
type Model struct {
	Phase  Phase
	GS     *game.GameState
	APIKey string
	Width  int
	Height int

	// Setup state
	NumHumans   int
	ModelChoice int // index into AIModels
	AIModels    []string

	// Menu state
	MenuCursor int

	// Suggestion building
	SuggestCharIdx int
	SuggestWeapIdx int
	SuggestRoomIdx int

	// Accusation building
	AccuseCharIdx int
	AccuseWeapIdx int
	AccuseRoomIdx int

	// Card showing loop
	ShowCardOrder      []int // Clockwise order of players to ask
	ShowCardCurrent    int   // Index into ShowCardOrder
	ShowCardSuggestion game.Suggestion
	ShowCardMatches    []game.Card // Cards the current responder can show
	ShowCardPick       int         // Cursor for picking a card
	ShownCardName      string      // The card that was shown
	ShowerIndex        int         // Who showed it
	PassedPlayers      []string    // Players who passed

	// Notes grid
	NotesGrid *NotesGrid

	// NotesScrollOffset for the compact read-only notes panel (on suggestion/accusation screens)
	NotesScrollOffset int

	// Notes screen: dual-pane focus (0 = notes grid, 1 = history)
	NotesPaneFocus      int
	HistoryScrollOffset int

	// Pending reveals per player index (shown at start of their next turn)
	PendingReveals map[int]*PendingReveal

	// PIN setup/check
	PINInput      string        // Current PIN being typed
	PINFirstEntry string        // First entry during setup confirmation
	PINError      string        // Error message to display
	PINNextAction PINNextAction // What to do after a successful PIN check

	// SkipNextHandoff: skip the handoff screen for the next human turn
	// (used when the player is already at the laptop, e.g., first turn after dealing)
	SkipNextHandoff bool

	// AI batch mode
	AIBatchMode       bool            // Whether we're in the middle of a batch of AI turns
	AILogScrollOffset int             // Scroll offset for PhaseAILog screen
	AILogNextAction   AILogNextAction // What to do after Enter on PhaseAILog
	AIBatchPendingMsg string          // Temporary message at bottom of log (handoff, show card prompt)
	AISpinner         spinner.Model

	// Error display
	ErrorMsg string
}

// New creates a new Model.
func New(apiKey string) Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = highlightStyle
	return Model{
		Phase: PhaseWelcome,
		AIModels: []string{
			"claude-opus-4-20250514",
			"claude-sonnet-4-20250514",
			"claude-haiku-235-20250414",
		},
		NumHumans:      1,
		ModelChoice:    1, // Default to Sonnet
		APIKey:         apiKey,
		PendingReveals: make(map[int]*PendingReveal),
		AISpinner:      s,
	}
}

func (m Model) Init() tea.Cmd {
	return m.AISpinner.Tick
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil

	case tea.KeyMsg:
		// Global quit
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		return m.handleKey(msg)

	case AIResultMsg:
		return m.handleAIResult(msg)

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.AISpinner, cmd = m.AISpinner.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m Model) View() string {
	switch m.Phase {
	case PhaseWelcome:
		return renderWelcome()
	case PhaseSetupHumans:
		return renderSetupHumans(m.NumHumans)
	case PhaseSetupModel:
		return renderSetupModel(m.AIModels, m.ModelChoice)
	case PhaseDealing:
		return renderDealing(m.GS)
	case PhaseHandoff:
		return renderHandoff(m.GS.CurrentPlayer().Name)
	case PhaseMenu:
		return renderMenu(m.GS, m.MenuCursor)
	case PhaseViewHand:
		return renderHand(m.GS, m.GS.Current)
	case PhaseViewHistory:
		return renderHistory(m.GS, m.GS.Current)
	case PhaseEditNotes:
		if m.NotesGrid != nil {
			notesActive := m.NotesPaneFocus == 0
			historyPanel := renderCompactHistory(m.GS, m.GS.Current, m.HistoryScrollOffset, 25, !notesActive)
			return m.NotesGrid.Render(m.GS, notesActive, historyPanel)
		}
		return "Loading notes..."
	case PhaseSuggestCharacter:
		return renderPickList("Choose a Character", game.Characters, m.SuggestCharIdx, m.compactNotes(), m.GS)
	case PhaseSuggestWeapon:
		return renderPickList("Choose a Weapon", game.Weapons, m.SuggestWeapIdx, m.compactNotes(), m.GS)
	case PhaseSuggestRoom:
		return renderPickList("Choose a Room", game.Rooms, m.SuggestRoomIdx, m.compactNotes(), m.GS)
	case PhaseSuggestConfirm:
		return renderSuggestConfirm(m.buildCurrentSuggestion(), m.compactNotes(), m.GS)
	case PhaseShowCardHandoff:
		name := m.GS.Players[m.ShowCardOrder[m.ShowCardCurrent]].Name
		return renderShowCardHandoff(name, m.GS.CurrentPlayer().Name, m.ShowCardSuggestion)
	case PhaseShowCardPick:
		responder := m.GS.Players[m.ShowCardOrder[m.ShowCardCurrent]]
		return renderShowCardPick(responder.Name, m.GS.CurrentPlayer().Name, m.ShowCardSuggestion, m.ShowCardMatches, m.ShowCardPick)
	case PhaseShowCardNone:
		responder := m.GS.Players[m.ShowCardOrder[m.ShowCardCurrent]]
		return renderShowCardNone(responder.Name, m.GS.CurrentPlayer().Name, m.ShowCardSuggestion)
	case PhaseShowPendingReveal:
		if pr, ok := m.PendingReveals[m.GS.Current]; ok {
			return renderPendingReveal(m.GS.CurrentPlayer().Name, pr)
		}
		return "No pending reveal."
	case PhaseAccuseCharacter:
		return renderPickList("ACCUSATION: Choose a Character", game.Characters, m.AccuseCharIdx, m.compactNotes(), m.GS)
	case PhaseAccuseWeapon:
		return renderPickList("ACCUSATION: Choose a Weapon", game.Weapons, m.AccuseWeapIdx, m.compactNotes(), m.GS)
	case PhaseAccuseRoom:
		return renderPickList("ACCUSATION: Choose a Room", game.Rooms, m.AccuseRoomIdx, m.compactNotes(), m.GS)
	case PhaseAccuseConfirm:
		return renderAccuseConfirm(m.buildCurrentAccusation(), m.compactNotes(), m.GS)
	case PhaseGameOver:
		return renderGameOver(m.GS)
	case PhaseAIBatch:
		return renderAIBatch(m.GS, m.GS.CurrentPlayer().Name, m.AISpinner.View(), m.Height)
	case PhaseAILog:
		return renderAILog(m.GS, m.AIBatchPendingMsg, m.AILogScrollOffset, m.Height)
	case PhasePINSetupAsk:
		return renderPINSetupAsk(m.GS.CurrentPlayer().Name)
	case PhasePINSetupEntry:
		return renderPINEntry(m.GS.CurrentPlayer().Name+": PIN Setup", "Enter a 4-digit PIN:", m.PINInput, m.PINError)
	case PhasePINSetupConfirm:
		return renderPINEntry(m.GS.CurrentPlayer().Name+": PIN Setup", "Confirm your PIN:", m.PINInput, m.PINError)
	case PhasePINCheck:
		pinPlayerName := m.GS.CurrentPlayer().Name
		if m.PINNextAction == PINNextShowCard {
			pinPlayerName = m.GS.Players[m.ShowCardOrder[m.ShowCardCurrent]].Name
		}
		return renderPINEntry(pinPlayerName, "Enter your PIN:", m.PINInput, m.PINError)
	default:
		return "Unknown phase"
	}
}

func (m Model) handleKey(msg tea.KeyMsg) (Model, tea.Cmd) {
	key := msg.String()

	switch m.Phase {
	case PhaseWelcome:
		if key == "enter" {
			m.Phase = PhaseSetupHumans
		}

	case PhaseSetupHumans:
		switch key {
		case "up", "k":
			if m.NumHumans > 0 {
				m.NumHumans--
			}
		case "down", "j":
			if m.NumHumans < 4 {
				m.NumHumans++
			}
		case "enter":
			if m.NumHumans < 4 {
				m.Phase = PhaseSetupModel
			} else {
				// All humans, skip model selection
				m.GS = game.NewGameState(m.NumHumans, "")
				m.Phase = PhaseDealing
			}
		}

	case PhaseSetupModel:
		switch key {
		case "up", "k":
			if m.ModelChoice > 0 {
				m.ModelChoice--
			}
		case "down", "j":
			if m.ModelChoice < len(m.AIModels)-1 {
				m.ModelChoice++
			}
		case "enter":
			model := m.AIModels[m.ModelChoice]
			m.GS = game.NewGameState(m.NumHumans, model)
			m.Phase = PhaseDealing
		}

	case PhaseDealing:
		if key == "enter" {
			m.SkipNextHandoff = true
			return m.startTurn()
		}

	case PhaseHandoff:
		if key == "enter" {
			return m.proceedToHumanTurn()
		}

	case PhaseMenu:
		switch key {
		case "up", "k":
			if m.MenuCursor > 0 {
				m.MenuCursor--
			}
		case "down", "j":
			if m.MenuCursor < 4 {
				m.MenuCursor++
			}
		case "enter":
			return m.handleMenuSelect()
		case "1":
			m.MenuCursor = 0
			return m.handleMenuSelect()
		case "2":
			m.MenuCursor = 1
			return m.handleMenuSelect()
		case "3":
			m.MenuCursor = 2
			return m.handleMenuSelect()
		case "4":
			m.MenuCursor = 3
			return m.handleMenuSelect()
		case "5":
			m.MenuCursor = 4
			return m.handleMenuSelect()
		}

	case PhaseViewHand:
		if key == "esc" || key == "enter" || key == "q" {
			m.Phase = PhaseMenu
		}

	case PhaseViewHistory:
		if key == "esc" || key == "enter" || key == "q" {
			m.Phase = PhaseMenu
		}

	case PhaseEditNotes:
		switch key {
		case "esc", "q":
			m.Phase = PhaseMenu
		case "tab":
			// Switch focus between notes grid and history pane
			m.NotesPaneFocus = (m.NotesPaneFocus + 1) % 2
		default:
			if m.NotesPaneFocus == 0 && m.NotesGrid != nil {
				// Notes grid is active
				switch key {
				case "up", "k":
					m.NotesGrid.MoveUp()
				case "down", "j":
					m.NotesGrid.MoveDown()
				case "left", "h":
					m.NotesGrid.MoveLeft()
				case "right", "l":
					m.NotesGrid.MoveRight()
				case "enter", " ":
					m.NotesGrid.Toggle(m.GS)
				}
			} else if m.NotesPaneFocus == 1 {
				// History pane is active
				switch key {
				case "up", "k":
					if m.HistoryScrollOffset > 0 {
						m.HistoryScrollOffset--
					}
				case "down", "j":
					m.HistoryScrollOffset++
				}
			}
		}

	case PhaseSuggestCharacter:
		switch key {
		case "up":
			if m.SuggestCharIdx > 0 {
				m.SuggestCharIdx--
			}
		case "down":
			if m.SuggestCharIdx < len(game.Characters)-1 {
				m.SuggestCharIdx++
			}
		case "k":
			m.NotesScrollOffset = clampNotesScrollForPhase(m.NotesScrollOffset-1, m.Phase)
		case "j":
			m.NotesScrollOffset = clampNotesScrollForPhase(m.NotesScrollOffset+1, m.Phase)
		case "enter":
			m.NotesScrollOffset = 0
			m.Phase = PhaseSuggestWeapon
		case "esc":
			m.Phase = PhaseMenu
		}

	case PhaseSuggestWeapon:
		switch key {
		case "up":
			if m.SuggestWeapIdx > 0 {
				m.SuggestWeapIdx--
			}
		case "down":
			if m.SuggestWeapIdx < len(game.Weapons)-1 {
				m.SuggestWeapIdx++
			}
		case "k":
			m.NotesScrollOffset = clampNotesScrollForPhase(m.NotesScrollOffset-1, m.Phase)
		case "j":
			m.NotesScrollOffset = clampNotesScrollForPhase(m.NotesScrollOffset+1, m.Phase)
		case "enter":
			m.NotesScrollOffset = 0
			m.Phase = PhaseSuggestRoom
		case "esc":
			m.NotesScrollOffset = 0
			m.Phase = PhaseSuggestCharacter
		}

	case PhaseSuggestRoom:
		switch key {
		case "up":
			if m.SuggestRoomIdx > 0 {
				m.SuggestRoomIdx--
			}
		case "down":
			if m.SuggestRoomIdx < len(game.Rooms)-1 {
				m.SuggestRoomIdx++
			}
		case "k":
			m.NotesScrollOffset = clampNotesScrollForPhase(m.NotesScrollOffset-1, m.Phase)
		case "j":
			m.NotesScrollOffset = clampNotesScrollForPhase(m.NotesScrollOffset+1, m.Phase)
		case "enter":
			m.NotesScrollOffset = 0
			m.Phase = PhaseSuggestConfirm
		case "esc":
			m.NotesScrollOffset = 0
			m.Phase = PhaseSuggestWeapon
		}

	case PhaseSuggestConfirm:
		switch key {
		case "enter", "y":
			return m.startShowCardLoop(m.buildCurrentSuggestion())
		case "esc", "n":
			m.Phase = PhaseSuggestRoom
		case "up", "k":
			m.NotesScrollOffset = clampNotesScrollForPhase(m.NotesScrollOffset-1, m.Phase)
		case "down", "j":
			m.NotesScrollOffset = clampNotesScrollForPhase(m.NotesScrollOffset+1, m.Phase)
		}

	case PhaseShowCardHandoff:
		if key == "enter" {
			respIdx := m.ShowCardOrder[m.ShowCardCurrent]
			responder := m.GS.Players[respIdx]
			if responder.PIN != "" {
				m.PINInput = ""
				m.PINError = ""
				m.PINNextAction = PINNextShowCard
				m.Phase = PhasePINCheck
				return m, nil
			}
			return m.handleShowCardReady()
		}

	case PhaseShowCardPick:
		return m.handleShowCardPickKey(key)

	case PhaseShowCardNone:
		if key == "enter" {
			return m.advanceShowCardLoop()
		}

	case PhaseShowPendingReveal:
		if key == "enter" {
			delete(m.PendingReveals, m.GS.Current)
			m.MenuCursor = 0
			m.Phase = PhaseMenu
		}

	case PhaseAccuseCharacter:
		switch key {
		case "up":
			if m.AccuseCharIdx > 0 {
				m.AccuseCharIdx--
			}
		case "down":
			if m.AccuseCharIdx < len(game.Characters)-1 {
				m.AccuseCharIdx++
			}
		case "k":
			m.NotesScrollOffset = clampNotesScrollForPhase(m.NotesScrollOffset-1, m.Phase)
		case "j":
			m.NotesScrollOffset = clampNotesScrollForPhase(m.NotesScrollOffset+1, m.Phase)
		case "enter":
			m.NotesScrollOffset = 0
			m.Phase = PhaseAccuseWeapon
		case "esc":
			m.Phase = PhaseMenu
		}

	case PhaseAccuseWeapon:
		switch key {
		case "up":
			if m.AccuseWeapIdx > 0 {
				m.AccuseWeapIdx--
			}
		case "down":
			if m.AccuseWeapIdx < len(game.Weapons)-1 {
				m.AccuseWeapIdx++
			}
		case "k":
			m.NotesScrollOffset = clampNotesScrollForPhase(m.NotesScrollOffset-1, m.Phase)
		case "j":
			m.NotesScrollOffset = clampNotesScrollForPhase(m.NotesScrollOffset+1, m.Phase)
		case "enter":
			m.NotesScrollOffset = 0
			m.Phase = PhaseAccuseRoom
		case "esc":
			m.NotesScrollOffset = 0
			m.Phase = PhaseAccuseCharacter
		}

	case PhaseAccuseRoom:
		switch key {
		case "up":
			if m.AccuseRoomIdx > 0 {
				m.AccuseRoomIdx--
			}
		case "down":
			if m.AccuseRoomIdx < len(game.Rooms)-1 {
				m.AccuseRoomIdx++
			}
		case "k":
			m.NotesScrollOffset = clampNotesScrollForPhase(m.NotesScrollOffset-1, m.Phase)
		case "j":
			m.NotesScrollOffset = clampNotesScrollForPhase(m.NotesScrollOffset+1, m.Phase)
		case "enter":
			m.NotesScrollOffset = 0
			m.Phase = PhaseAccuseConfirm
		case "esc":
			m.NotesScrollOffset = 0
			m.Phase = PhaseAccuseWeapon
		}

	case PhaseAccuseConfirm:
		switch key {
		case "enter", "y":
			accusation := m.buildCurrentAccusation()
			m.GS.Accuse(accusation)
			m.Phase = PhaseGameOver
		case "esc", "n":
			m.Phase = PhaseAccuseRoom
		case "up", "k":
			m.NotesScrollOffset = clampNotesScrollForPhase(m.NotesScrollOffset-1, m.Phase)
		case "down", "j":
			m.NotesScrollOffset = clampNotesScrollForPhase(m.NotesScrollOffset+1, m.Phase)
		}

	case PhaseGameOver:
		if key == "enter" || key == "q" {
			return m, tea.Quit
		}

	case PhaseAILog:
		switch key {
		case "enter":
			switch m.AILogNextAction {
			case AILogNextShowCard:
				// Human needs to show a card — go to PIN check or card pick
				m.AILogNextAction = AILogNextTurn // reset for next time
				respIdx := m.ShowCardOrder[m.ShowCardCurrent]
				responder := m.GS.Players[respIdx]
				if responder.PIN != "" {
					m.PINInput = ""
					m.PINError = ""
					m.PINNextAction = PINNextShowCard
					m.Phase = PhasePINCheck
					return m, nil
				}
				return m.handleShowCardReady()
			case AILogNextQuit:
				return m, tea.Quit
			default:
				// The handoff is already in the log — go directly to the human's turn
				return m.proceedToHumanTurn()
			}
		case "up", "k":
			if m.AILogScrollOffset > 0 {
				m.AILogScrollOffset--
			}
		case "down", "j":
			m.AILogScrollOffset++
		case "g":
			m.AILogScrollOffset = 0
		case "G":
			m.AILogScrollOffset = 999999
		}
		// Clamp scroll offset to valid range
		m.AILogScrollOffset = m.clampAILogScroll()

	case PhasePINSetupAsk:
		switch key {
		case "y":
			m.PINInput = ""
			m.PINError = ""
			m.Phase = PhasePINSetupEntry
		case "n":
			// Skip PIN, mark setup done, proceed to turn
			m.GS.CurrentPlayer().PINSetupDone = true
			return m.proceedAfterPINSetup()
		}

	case PhasePINSetupEntry:
		return m.handlePINInput(key, func() (Model, tea.Cmd) {
			// PIN entered, move to confirm
			m.PINFirstEntry = m.PINInput
			m.PINInput = ""
			m.PINError = ""
			m.Phase = PhasePINSetupConfirm
			return m, nil
		}, func() (Model, tea.Cmd) {
			// Esc: go back to ask screen
			m.PINInput = ""
			m.PINError = ""
			m.Phase = PhasePINSetupAsk
			return m, nil
		})

	case PhasePINSetupConfirm:
		return m.handlePINInput(key, func() (Model, tea.Cmd) {
			// Check if PINs match
			if m.PINInput == m.PINFirstEntry {
				m.GS.CurrentPlayer().PIN = m.PINInput
				m.GS.CurrentPlayer().PINSetupDone = true
				m.PINInput = ""
				m.PINFirstEntry = ""
				m.PINError = ""
				return m.proceedAfterPINSetup()
			}
			// PINs don't match
			m.PINInput = ""
			m.PINFirstEntry = ""
			m.PINError = "PINs don't match. Try again."
			m.Phase = PhasePINSetupEntry
			return m, nil
		}, func() (Model, tea.Cmd) {
			// Esc: go back to ask screen
			m.PINInput = ""
			m.PINFirstEntry = ""
			m.PINError = ""
			m.Phase = PhasePINSetupAsk
			return m, nil
		})

	case PhasePINCheck:
		return m.handlePINInput(key, func() (Model, tea.Cmd) {
			// Determine which player's PIN to check
			var expectedPIN string
			switch m.PINNextAction {
			case PINNextShowCard:
				respIdx := m.ShowCardOrder[m.ShowCardCurrent]
				expectedPIN = m.GS.Players[respIdx].PIN
			default:
				expectedPIN = m.GS.CurrentPlayer().PIN
			}

			if m.PINInput == expectedPIN {
				m.PINInput = ""
				m.PINError = ""
				switch m.PINNextAction {
				case PINNextShowCard:
					return m.handleShowCardReady()
				default:
					// Proceed to pending reveal or menu
					if _, ok := m.PendingReveals[m.GS.Current]; ok {
						m.Phase = PhaseShowPendingReveal
					} else {
						m.MenuCursor = 0
						m.Phase = PhaseMenu
					}
					return m, nil
				}
			}
			// Wrong PIN
			m.PINInput = ""
			m.PINError = "Wrong PIN. Try again."
			return m, nil
		}, nil) // No escape from PIN check
	}

	return m, nil
}

// proceedAfterPINSetup is called after a player finishes (or skips) PIN setup.
// Goes to pending reveal or menu.
func (m Model) proceedAfterPINSetup() (Model, tea.Cmd) {
	if _, ok := m.PendingReveals[m.GS.Current]; ok {
		m.Phase = PhaseShowPendingReveal
		return m, nil
	}
	m.MenuCursor = 0
	m.Phase = PhaseMenu
	return m, nil
}

// handlePINInput processes digit input, backspace, and enter for PIN entry screens.
// onSubmit is called when the user presses Enter with a 4-digit PIN.
// onEsc is called when the user presses Esc (nil means Esc is disabled).
func (m Model) handlePINInput(key string, onSubmit func() (Model, tea.Cmd), onEsc func() (Model, tea.Cmd)) (Model, tea.Cmd) {
	switch {
	case key >= "0" && key <= "9":
		if len(m.PINInput) < 4 {
			m.PINInput += key
			m.PINError = ""
		}
	case key == "backspace":
		if len(m.PINInput) > 0 {
			m.PINInput = m.PINInput[:len(m.PINInput)-1]
			m.PINError = ""
		}
	case key == "enter":
		if len(m.PINInput) == 4 {
			return onSubmit()
		}
		if len(m.PINInput) > 0 {
			m.PINError = "PIN must be 4 digits."
		}
	case key == "esc":
		if onEsc != nil {
			return onEsc()
		}
	}
	return m, nil
}

func (m Model) handleMenuSelect() (Model, tea.Cmd) {
	switch m.MenuCursor {
	case 0: // View hand
		m.Phase = PhaseViewHand
	case 1: // View history
		m.Phase = PhaseViewHistory
	case 2: // Edit notes
		m.NotesGrid = NewNotesGrid(m.GS.Current)
		m.NotesPaneFocus = 0
		m.HistoryScrollOffset = 0
		m.Phase = PhaseEditNotes
	case 3: // Make suggestion
		m.SuggestCharIdx = 0
		m.SuggestWeapIdx = 0
		m.SuggestRoomIdx = 0
		m.NotesScrollOffset = 0
		m.Phase = PhaseSuggestCharacter
	case 4: // Make accusation
		m.AccuseCharIdx = 0
		m.AccuseWeapIdx = 0
		m.AccuseRoomIdx = 0
		m.NotesScrollOffset = 0
		m.Phase = PhaseAccuseCharacter
	}
	return m, nil
}

// proceedToHumanTurn is called when a human player is at the laptop
// and we need to navigate them through PIN setup / pending reveal / menu.
func (m Model) proceedToHumanTurn() (Model, tea.Cmd) {
	p := m.GS.CurrentPlayer()

	// First turn? Ask about PIN setup (only if multiple humans)
	if !p.PINSetupDone {
		if m.NumHumans > 1 {
			m.PINInput = ""
			m.PINError = ""
			m.Phase = PhasePINSetupAsk
			return m, nil
		}
		p.PINSetupDone = true
	}

	// Has PIN? Check it
	if p.PIN != "" {
		m.PINInput = ""
		m.PINError = ""
		m.PINNextAction = PINNextTurn
		m.Phase = PhasePINCheck
		return m, nil
	}

	// No PIN, check pending reveal
	if _, ok := m.PendingReveals[m.GS.Current]; ok {
		m.Phase = PhaseShowPendingReveal
		return m, nil
	}

	// Straight to menu
	m.MenuCursor = 0
	m.Phase = PhaseMenu
	return m, nil
}

func (m Model) startTurn() (Model, tea.Cmd) {
	if m.GS.GameOver {
		m.Phase = PhaseGameOver
		return m, nil
	}

	p := m.GS.CurrentPlayer()
	if p.IsHuman {
		m.GS.AutoFillNotes(m.GS.Current)
		m.AIBatchMode = false

		if m.SkipNextHandoff {
			m.SkipNextHandoff = false
			return m.proceedToHumanTurn()
		}

		m.Phase = PhaseHandoff
		return m, nil
	}

	// AI turn — start or continue batch mode
	if !m.AIBatchMode {
		m.AIBatchMode = true
		m.AILogScrollOffset = 0
		m.AIBatchPendingMsg = ""
	}
	m.Phase = PhaseAIBatch
	return m, m.aiThinkCmd()
}

func (m Model) aiThinkCmd() tea.Cmd {
	gs := m.GS
	playerIdx := gs.Current
	apiKey := m.APIKey
	model := gs.AIModel

	return func() tea.Msg {
		resp, err := ai.DecideTurn(apiKey, model, gs, playerIdx)
		return AIResultMsg{Response: resp, Err: err}
	}
}

// continueAIBatch advances to the next player after an AI turn resolves.
// If the next player is AI, fires another API call.
// If the next player is human, transitions to PhaseAILog.
func (m Model) continueAIBatch() (Model, tea.Cmd) {
	m.GS.NextPlayer()

	if m.GS.GameOver {
		m.Phase = PhaseGameOver
		return m, nil
	}

	p := m.GS.CurrentPlayer()
	if p.IsHuman {
		// Batch is done — show the log with handoff message
		m.GS.AutoFillNotes(m.GS.Current)
		m.AIBatchMode = false
		m.AIBatchPendingMsg = highlightStyle.Render(fmt.Sprintf("     Pass the laptop to %s. Press Enter when ready.", p.Name))
		m.AILogScrollOffset = 999999 // auto-scroll to bottom
		m.AILogNextAction = AILogNextTurn
		m.Phase = PhaseAILog
		return m, nil
	}

	// Next player is also AI — continue the batch
	m.Phase = PhaseAIBatch
	return m, m.aiThinkCmd()
}

func (m Model) handleAIResult(msg AIResultMsg) (Model, tea.Cmd) {
	player := m.GS.CurrentPlayer()

	if msg.Err != nil {
		m.AIBatchPendingMsg = errorStyle.Render(fmt.Sprintf(
			"     %s encountered an error: %s", player.Name, msg.Err))
		m.AILogScrollOffset = 999999
		m.AILogNextAction = AILogNextQuit
		m.Phase = PhaseAILog
		return m, nil
	}

	resp := msg.Response

	if resp.Action == "accuse" {
		// AI makes an accusation
		char, _ := game.FindCharacterByName(resp.Character)
		weap, _ := game.FindWeaponByName(resp.Weapon)
		room, _ := game.FindRoomByName(resp.Room)
		accusation := game.Suggestion{Character: char, Weapon: weap, Room: room}
		m.GS.Accuse(accusation)
		m.Phase = PhaseGameOver
		return m, nil
	}

	// AI makes a suggestion
	char, _ := game.FindCharacterByName(resp.Character)
	weap, _ := game.FindWeaponByName(resp.Weapon)
	room, _ := game.FindRoomByName(resp.Room)
	suggestion := game.Suggestion{Character: char, Weapon: weap, Room: room}

	// Resolve the show-card loop for AI suggestion
	return m.resolveAISuggestion(suggestion)
}

func (m Model) resolveAISuggestion(suggestion game.Suggestion) (Model, tea.Cmd) {
	order := game.ResolveSuggestionOrder(m.GS.Current)
	var passedPlayers []string

	for _, respIdx := range order {
		responder := m.GS.Players[respIdx]
		matches := responder.MatchingCards(suggestion)

		if len(matches) == 0 {
			passedPlayers = append(passedPlayers, responder.Name)
			continue
		}

		// This responder has cards to show
		if responder.IsHuman {
			// Set up the show-card state
			m.ShowCardSuggestion = suggestion
			m.ShowCardOrder = order
			m.PassedPlayers = passedPlayers

			// Find the index of this responder in our order
			for i, idx := range order {
				if idx == respIdx {
					m.ShowCardCurrent = i
					break
				}
			}

			m.ShowCardMatches = matches
			m.ShowCardPick = 0

			if m.AIBatchMode {
				if len(matches) == 1 {
					// Only one card — auto-resolve without interrupting the user
					return m.resolveShowCard(matches[0])
				}

				// 2+ matches — need to ask the human which card to show
				// Record the suggestion first so it shows in the history log
				// (but without a shower — we'll update after the human picks)
				m.AIBatchPendingMsg = highlightStyle.Render(
					fmt.Sprintf("     %s, you need to show a card. Press Enter when ready.", responder.Name))
				m.AILogScrollOffset = 999999 // auto-scroll to bottom
				m.AILogNextAction = AILogNextShowCard
				m.Phase = PhaseAILog
				return m, nil
			}

			// Not in batch mode — use the normal handoff screen
			m.Phase = PhaseShowCardHandoff
			return m, nil
		}

		// AI responder — resolve immediately (pick first matching card)
		cardName := matches[0].Name
		m.GS.RecordSuggestion(suggestion, respIdx, cardName, passedPlayers)
		return m.continueAIBatch()
	}

	// Nobody could show a card
	m.GS.RecordSuggestion(suggestion, -1, "", passedPlayers)
	return m.continueAIBatch()
}

func (m Model) startShowCardLoop(suggestion game.Suggestion) (Model, tea.Cmd) {
	order := game.ResolveSuggestionOrder(m.GS.Current)
	m.ShowCardSuggestion = suggestion
	m.ShowCardOrder = order
	m.ShowCardCurrent = 0
	m.PassedPlayers = nil
	m.ShownCardName = ""
	m.ShowerIndex = -1

	return m.processCurrentShowCard()
}

func (m Model) processCurrentShowCard() (Model, tea.Cmd) {
	if m.ShowCardCurrent >= len(m.ShowCardOrder) {
		// Nobody showed anything
		m.GS.RecordSuggestion(m.ShowCardSuggestion, -1, "", m.PassedPlayers)

		if m.GS.CurrentPlayer().IsHuman {
			m.PendingReveals[m.GS.Current] = &PendingReveal{
				Suggestion:   m.ShowCardSuggestion,
				NobodyShowed: true,
			}
			m.GS.NextPlayer()
			return m.startTurn()
		}

		return m.continueAIBatch()
	}

	respIdx := m.ShowCardOrder[m.ShowCardCurrent]
	responder := m.GS.Players[respIdx]
	matches := responder.MatchingCards(m.ShowCardSuggestion)
	m.ShowCardMatches = matches
	m.ShowCardPick = 0

	if len(matches) == 0 {
		m.PassedPlayers = append(m.PassedPlayers, responder.Name)
		m.ShowCardCurrent++
		return m.processCurrentShowCard()
	}

	if responder.IsHuman {
		m.Phase = PhaseShowCardHandoff
		return m, nil
	}

	// AI responder — pick first matching card immediately, no API call needed
	cardName := matches[0].Name
	m.GS.RecordSuggestion(m.ShowCardSuggestion, respIdx, cardName, m.PassedPlayers)

	suggester := m.GS.CurrentPlayer()
	if suggester.IsHuman {
		// Human was the suggester — store pending reveal
		m.PendingReveals[m.GS.Current] = &PendingReveal{
			Suggestion: m.ShowCardSuggestion,
			ShowerName: responder.Name,
			CardName:   cardName,
		}
		m.GS.NextPlayer()
		return m.startTurn()
	}

	// AI suggester — suggestion was already recorded, continue batch
	return m.continueAIBatch()
}

func (m Model) handleShowCardReady() (Model, tea.Cmd) {
	respIdx := m.ShowCardOrder[m.ShowCardCurrent]
	responder := m.GS.Players[respIdx]
	matches := responder.MatchingCards(m.ShowCardSuggestion)

	if len(matches) == 0 {
		m.Phase = PhaseShowCardNone
		return m, nil
	}

	if len(matches) == 1 {
		// Only one card — auto-select it, no need to ask
		return m.resolveShowCard(matches[0])
	}

	m.ShowCardMatches = matches
	m.ShowCardPick = 0
	m.Phase = PhaseShowCardPick
	return m, nil
}

func (m Model) handleShowCardPickKey(key string) (Model, tea.Cmd) {
	switch key {
	case "up", "k":
		if m.ShowCardPick > 0 {
			m.ShowCardPick--
		}
	case "down", "j":
		if m.ShowCardPick < len(m.ShowCardMatches)-1 {
			m.ShowCardPick++
		}
	case "enter":
		return m.resolveShowCard(m.ShowCardMatches[m.ShowCardPick])
	}
	return m, nil
}

// resolveShowCard handles the logic after a human picks (or auto-selects) a card to show.
func (m Model) resolveShowCard(chosenCard game.Card) (Model, tea.Cmd) {
	respIdx := m.ShowCardOrder[m.ShowCardCurrent]

	// Record the suggestion
	m.GS.RecordSuggestion(m.ShowCardSuggestion, respIdx, chosenCard.Name, m.PassedPlayers)

	suggester := m.GS.CurrentPlayer()
	if suggester.IsHuman {
		// Store pending reveal for the suggester to see at their next turn
		m.PendingReveals[m.GS.Current] = &PendingReveal{
			Suggestion: m.ShowCardSuggestion,
			ShowerName: m.GS.Players[respIdx].Name,
			CardName:   chosenCard.Name,
		}
		m.GS.NextPlayer()

		// If the next player is the same human who just showed the card,
		// skip the handoff — they're already at the laptop
		if m.GS.Current == respIdx && m.GS.Players[respIdx].IsHuman {
			m.GS.AutoFillNotes(m.GS.Current)
			m.AIBatchMode = false
			return m.proceedToHumanTurn()
		}
		return m.startTurn()
	}
	// AI was the suggester — suggestion was already recorded, continue batch
	return m.continueAIBatch()
}

func (m Model) advanceShowCardLoop() (Model, tea.Cmd) {
	respIdx := m.ShowCardOrder[m.ShowCardCurrent]
	m.PassedPlayers = append(m.PassedPlayers, m.GS.Players[respIdx].Name)
	m.ShowCardCurrent++
	return m.processCurrentShowCard()
}

func (m Model) buildCurrentSuggestion() game.Suggestion {
	return game.Suggestion{
		Character: game.Characters[m.SuggestCharIdx],
		Weapon:    game.Weapons[m.SuggestWeapIdx],
		Room:      game.Rooms[m.SuggestRoomIdx],
	}
}

func (m Model) buildCurrentAccusation() game.Suggestion {
	return game.Suggestion{
		Character: game.Characters[m.AccuseCharIdx],
		Weapon:    game.Weapons[m.AccuseWeapIdx],
		Room:      game.Rooms[m.AccuseRoomIdx],
	}
}

// notesFilterForPhase returns the card type filter for the current phase.
// Returns nil for phases that should show all cards.
func notesFilterForPhase(phase Phase) *game.CardType {
	switch phase {
	case PhaseSuggestCharacter, PhaseAccuseCharacter:
		ct := game.CharacterCard
		return &ct
	case PhaseSuggestWeapon, PhaseAccuseWeapon:
		ct := game.WeaponCard
		return &ct
	case PhaseSuggestRoom, PhaseAccuseRoom:
		ct := game.RoomCard
		return &ct
	default:
		return nil // confirm screens and others show all
	}
}

// clampAILogScroll computes the valid scroll range for the AI log and clamps the current offset.
func (m Model) clampAILogScroll() int {
	lines := renderHistoryLog(m.GS, -1, false, false)
	if m.AIBatchPendingMsg != "" {
		lines = append(lines, m.AIBatchPendingMsg)
	}
	termHeight := m.Height
	if termHeight <= 0 {
		termHeight = 40
	}
	available := termHeight - 6
	if available < 5 {
		available = 5
	}
	maxScroll := len(lines) - available
	if maxScroll < 0 {
		maxScroll = 0
	}
	offset := m.AILogScrollOffset
	if offset < 0 {
		offset = 0
	}
	if offset > maxScroll {
		offset = maxScroll
	}
	return offset
}

// compactNotes builds the read-only compact notes panel for the current player.
// Returns empty string if the current player is not human.
func (m Model) compactNotes() string {
	if m.GS == nil || !m.GS.CurrentPlayer().IsHuman {
		return ""
	}
	filter := notesFilterForPhase(m.Phase)
	return RenderCompactNotes(m.GS, m.GS.Current, m.NotesScrollOffset, 20, filter)
}

// clampNotesScroll ensures the scroll offset stays within valid bounds for the current phase.
func clampNotesScrollForPhase(offset int, phase Phase) int {
	filter := notesFilterForPhase(phase)
	maxScroll := MaxNotesScroll(20, filter)
	if offset < 0 {
		return 0
	}
	if offset > maxScroll {
		return maxScroll
	}
	return offset
}

func joinStrings(s []string) string {
	result := ""
	for i, str := range s {
		if i > 0 {
			result += ", "
		}
		result += str
	}
	return result
}
