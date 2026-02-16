package tui

import (
	"fmt"
	"strconv"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	focusedStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	blurredStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	cursorStyle         = focusedStyle
	noStyle             = lipgloss.NewStyle()
	helpStyle           = blurredStyle
	cursorModeHelpStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))

	focusedButton = focusedStyle.Render("[ Submit ]")
	blurredButton = fmt.Sprintf("[ %s ]", blurredStyle.Render("Submit"))
)

// PromptConfig tells the TUI which fields need prompting and carries
// default values for every field.
type PromptConfig struct {
	PromptWidth       bool
	PromptHeight      bool
	PromptMultiplayer bool
	PromptPowerups    bool

	Width       int
	Height      int
	Multiplayer bool
	Powerups    bool
}

// PromptResult holds the final values after the user completes the prompts.
type PromptResult struct {
	Width       int
	Height      int
	Multiplayer bool
	Powerups    bool
	Cancelled   bool
}

// promptField describes one interactive field rendered in the TUI.
type promptField struct {
	kind  string // "text" or "toggle"
	label string
	key   string // "width", "height", "multiplayer", "powerups"
}

// Model is the Bubble Tea model for the settings prompt.
type Model struct {
	fields     []promptField
	textInputs map[string]textinput.Model
	toggles    map[string]bool
	focusIndex int
	cursorMode cursor.Mode
	submitted  bool
	cancelled  bool
	defaults   PromptConfig
}

// Result extracts the final PromptResult from the model after the program exits.
func (m Model) Result() PromptResult {
	if m.cancelled {
		return PromptResult{Cancelled: true}
	}

	width := m.defaults.Width
	height := m.defaults.Height
	multiplayer := m.defaults.Multiplayer
	powerups := m.defaults.Powerups

	if ti, ok := m.textInputs["width"]; ok {
		if v, err := strconv.Atoi(ti.Value()); err == nil && v > 0 {
			width = v
		}
	}
	if ti, ok := m.textInputs["height"]; ok {
		if v, err := strconv.Atoi(ti.Value()); err == nil && v > 0 {
			height = v
		}
	}
	if v, ok := m.toggles["multiplayer"]; ok {
		multiplayer = v
	}
	if v, ok := m.toggles["powerups"]; ok {
		powerups = v
	}

	return PromptResult{
		Width:       width,
		Height:      height,
		Multiplayer: multiplayer,
		Powerups:    powerups,
	}
}

// InitialModel builds a Model that only prompts for the fields specified in cfg.
func InitialModel(cfg PromptConfig) Model {
	m := Model{
		textInputs: make(map[string]textinput.Model),
		toggles:    make(map[string]bool),
		defaults:   cfg,
	}

	if cfg.PromptWidth {
		m.fields = append(m.fields, promptField{kind: "text", label: "Width", key: "width"})
	}
	if cfg.PromptHeight {
		m.fields = append(m.fields, promptField{kind: "text", label: "Height", key: "height"})
	}
	if cfg.PromptMultiplayer {
		m.fields = append(m.fields, promptField{kind: "toggle", label: "Multiplayer", key: "multiplayer"})
	}
	if cfg.PromptPowerups {
		m.fields = append(m.fields, promptField{kind: "toggle", label: "Power-ups", key: "powerups"})
	}

	for _, f := range m.fields {
		switch f.kind {
		case "text":
			ti := textinput.New()
			ti.Cursor.Style = cursorStyle
			ti.CharLimit = 10
			ti.Placeholder = f.label
			switch f.key {
			case "width":
				ti.SetValue(strconv.Itoa(cfg.Width))
			case "height":
				ti.SetValue(strconv.Itoa(cfg.Height))
			}
			m.textInputs[f.key] = ti
		case "toggle":
			switch f.key {
			case "multiplayer":
				m.toggles[f.key] = cfg.Multiplayer
			case "powerups":
				m.toggles[f.key] = cfg.Powerups
			}
		}
	}

	m.applyFocus()
	return m
}

// applyFocus sets visual focus to the field at m.focusIndex.
func (m *Model) applyFocus() {
	for i, f := range m.fields {
		if f.kind == "text" {
			ti := m.textInputs[f.key]
			if i == m.focusIndex {
				ti.Focus()
				ti.PromptStyle = focusedStyle
				ti.TextStyle = focusedStyle
			} else {
				ti.Blur()
				ti.PromptStyle = noStyle
				ti.TextStyle = noStyle
			}
			m.textInputs[f.key] = ti
		}
	}
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}
