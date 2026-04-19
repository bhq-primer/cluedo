package ai

import (
	"bytes"
	"cluedo/game"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const anthropicAPIURL = "https://api.anthropic.com/v1/messages"

// SuggestionResponse is the structured response from the AI for making a suggestion.
type SuggestionResponse struct {
	Action    string `json:"action"`    // "suggest" or "accuse"
	Character string `json:"character"` // Character name
	Weapon    string `json:"weapon"`    // Weapon name
	Room      string `json:"room"`      // Room name
	Reasoning string `json:"reasoning"` // Brief explanation
}

// ShowCardResponse is the structured response from the AI for choosing which card to show.
type ShowCardResponse struct {
	Card      string `json:"card"`      // Card name to show
	Reasoning string `json:"reasoning"` // Brief explanation
}

type apiMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type apiRequest struct {
	Model     string       `json:"model"`
	MaxTokens int          `json:"max_tokens"`
	System    string       `json:"system"`
	Messages  []apiMessage `json:"messages"`
}

type apiContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

type apiResponse struct {
	Content []apiContentBlock `json:"content"`
	Error   *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func callClaude(apiKey, model, systemPrompt, userPrompt string) (string, error) {
	req := apiRequest{
		Model:     model,
		MaxTokens: 1024,
		System:    systemPrompt,
		Messages: []apiMessage{
			{Role: "user", Content: userPrompt},
		},
	}

	body, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", anthropicAPIURL, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", apiKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("API call failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	var apiResp apiResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return "", fmt.Errorf("unmarshal response: %w", err)
	}

	if apiResp.Error != nil {
		return "", fmt.Errorf("API error: %s", apiResp.Error.Message)
	}

	if len(apiResp.Content) == 0 {
		return "", fmt.Errorf("empty response from API")
	}

	return apiResp.Content[0].Text, nil
}

func buildSystemPrompt() string {
	return `You are an AI player in a game of Cluedo (Clue). You must reason carefully about which cards other players have based on the history of suggestions and card showings.

RULES:
- There are 6 characters, 6 weapons, and 9 rooms (21 cards total).
- 3 cards (1 character, 1 weapon, 1 room) are hidden as the "solution".
- The remaining 18 cards are dealt to 4 players.
- On each turn, a player suggests a character+weapon+room combination.
- Players clockwise must show a matching card if they have one, or pass.
- Only the suggesting player sees which card was shown.
- You can make an accusation to guess the solution. If wrong, the game ends badly.

IMPORTANT:
- Only accuse when you are CERTAIN of all three solution cards.
- When suggesting, try to gather new information about cards you haven't identified yet.
- Track which players passed (they don't have ANY of the suggested cards).
- Track which cards you've been shown privately.

CRITICAL: Your response must contain ONLY a valid JSON object. No reasoning, no explanation, no text before or after the JSON. Just the raw JSON object.`
}

func buildTurnPrompt(gs *game.GameState, playerIdx int) string {
	p := gs.Players[playerIdx]
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("You are %s (Player %d).\n\n", p.Name, playerIdx+1))

	// Hand
	sb.WriteString("YOUR HAND:\n")
	for _, c := range p.Hand {
		sb.WriteString(fmt.Sprintf("  - %s (%s)\n", c.Name, c.Type.String()))
	}

	// All cards for reference
	sb.WriteString("\nALL CHARACTERS: ")
	names := make([]string, len(game.Characters))
	for i, c := range game.Characters {
		names[i] = c.Name
	}
	sb.WriteString(strings.Join(names, ", "))

	sb.WriteString("\nALL WEAPONS: ")
	names = make([]string, len(game.Weapons))
	for i, c := range game.Weapons {
		names[i] = c.Name
	}
	sb.WriteString(strings.Join(names, ", "))

	sb.WriteString("\nALL ROOMS: ")
	names = make([]string, len(game.Rooms))
	for i, c := range game.Rooms {
		names[i] = c.Name
	}
	sb.WriteString(strings.Join(names, ", "))

	// Players
	sb.WriteString("\n\nPLAYERS:\n")
	for i, pl := range gs.Players {
		marker := ""
		if i == playerIdx {
			marker = " (YOU)"
		}
		kind := "Human"
		if !pl.IsHuman {
			kind = "AI"
		}
		sb.WriteString(fmt.Sprintf("  Player %d: %s (%s)%s\n", i+1, pl.Name, kind, marker))
	}

	// History
	sb.WriteString("\nGAME HISTORY:\n")
	if len(gs.History) == 0 {
		sb.WriteString("  No suggestions made yet.\n")
	}
	for _, h := range gs.History {
		sb.WriteString(fmt.Sprintf("  Turn %d: %s suggested %s\n", h.Turn, h.SuggesterName, h.Suggestion.String()))
		if len(h.PassedPlayers) > 0 {
			sb.WriteString(fmt.Sprintf("    Passed (had none): %s\n", strings.Join(h.PassedPlayers, ", ")))
		}
		if h.ShowerIndex >= 0 {
			sb.WriteString(fmt.Sprintf("    %s showed a card", h.ShowerName))
			// If we were the suggester, we know which card was shown
			if h.SuggesterIndex == playerIdx && h.ShownCard != "" {
				sb.WriteString(fmt.Sprintf(" (showed you: %s)", h.ShownCard))
			}
			sb.WriteString("\n")
		} else {
			sb.WriteString("    Nobody could show a card!\n")
		}
	}

	sb.WriteString("\nDecide your action. You can either 'suggest' (to gather information) or 'accuse' (if you're CERTAIN of the solution).\n")
	sb.WriteString("Respond with ONLY a JSON object in this format:\n")
	sb.WriteString(`{"action": "suggest" or "accuse", "character": "...", "weapon": "...", "room": "...", "reasoning": "brief explanation"}`)
	sb.WriteString("\n\nUse the EXACT card names from the lists above.")

	return sb.String()
}

func buildShowCardPrompt(gs *game.GameState, playerIdx int, suggestion game.Suggestion, matchingCards []game.Card) string {
	p := gs.Players[playerIdx]
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("You are %s.\n", p.Name))
	sb.WriteString(fmt.Sprintf("A suggestion was made: %s\n", suggestion.String()))
	sb.WriteString("You have the following matching cards and must show exactly one:\n")
	for _, c := range matchingCards {
		sb.WriteString(fmt.Sprintf("  - %s\n", c.Name))
	}
	sb.WriteString("\nChoose which card to reveal. Prefer showing a card that the suggester might already know about (from previous showings) to minimize information leakage.\n")
	sb.WriteString("Respond with ONLY a JSON object: {\"card\": \"exact card name\", \"reasoning\": \"brief explanation\"}")

	return sb.String()
}

// DecideTurn asks the AI to decide what to do on its turn.
func DecideTurn(apiKey, model string, gs *game.GameState, playerIdx int) (*SuggestionResponse, error) {
	systemPrompt := buildSystemPrompt()
	userPrompt := buildTurnPrompt(gs, playerIdx)

	text, err := callClaude(apiKey, model, systemPrompt, userPrompt)
	if err != nil {
		return nil, err
	}

	// Extract JSON from the response (handle potential markdown wrapping)
	text = extractJSON(text)

	var resp SuggestionResponse
	if err := json.Unmarshal([]byte(text), &resp); err != nil {
		return nil, fmt.Errorf("failed to parse AI response: %w\nRaw: %s", err, text)
	}

	// Validate the response
	if resp.Action != "suggest" && resp.Action != "accuse" {
		resp.Action = "suggest" // Default to suggest if invalid
	}

	return &resp, nil
}

// DecideShowCard asks the AI to choose which card to show.
func DecideShowCard(apiKey, model string, gs *game.GameState, playerIdx int, suggestion game.Suggestion, matchingCards []game.Card) (*ShowCardResponse, error) {
	systemPrompt := buildSystemPrompt()
	userPrompt := buildShowCardPrompt(gs, playerIdx, suggestion, matchingCards)

	text, err := callClaude(apiKey, model, systemPrompt, userPrompt)
	if err != nil {
		return nil, err
	}

	text = extractJSON(text)

	var resp ShowCardResponse
	if err := json.Unmarshal([]byte(text), &resp); err != nil {
		// If parsing fails, just pick the first matching card
		return &ShowCardResponse{Card: matchingCards[0].Name, Reasoning: "fallback"}, nil
	}

	// Validate the chosen card is actually in the matching set
	valid := false
	for _, c := range matchingCards {
		if c.Name == resp.Card {
			valid = true
			break
		}
	}
	if !valid {
		resp.Card = matchingCards[0].Name
	}

	return &resp, nil
}

// extractJSON tries to extract a valid JSON object from text that might have
// reasoning, markdown formatting, or other non-JSON content mixed in.
func extractJSON(text string) string {
	text = strings.TrimSpace(text)

	// Remove markdown code block if present
	if strings.Contains(text, "```") {
		lines := strings.Split(text, "\n")
		var jsonLines []string
		inBlock := false
		for _, line := range lines {
			if strings.HasPrefix(strings.TrimSpace(line), "```") {
				inBlock = !inBlock
				continue
			}
			if inBlock {
				jsonLines = append(jsonLines, line)
			}
		}
		if len(jsonLines) > 0 {
			text = strings.Join(jsonLines, "\n")
		}
	}

	// Try to find a valid JSON object by testing from each '{' position.
	// This handles cases where the AI outputs reasoning text containing
	// curly braces before the actual JSON object.
	for i := 0; i < len(text); i++ {
		if text[i] != '{' {
			continue
		}
		// Try matching from the last '}' backwards
		for j := len(text); j > i; j-- {
			if text[j-1] != '}' {
				continue
			}
			candidate := text[i:j]
			var raw json.RawMessage
			if json.Unmarshal([]byte(candidate), &raw) == nil {
				return candidate
			}
		}
	}

	// Fallback: return trimmed text as-is
	return strings.TrimSpace(text)
}
