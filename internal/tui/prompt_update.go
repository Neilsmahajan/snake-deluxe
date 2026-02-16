package tui

import (
	"github.com/charmbracelet/bubbles/cursor"
	tea "github.com/charmbracelet/bubbletea"
)

// totalItems returns the number of focusable items (fields + submit button).
func (m Model) totalItems() int {
	return len(m.fields) + 1 // +1 for the submit button
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.cancelled = true
			return m, tea.Quit

		// Change cursor mode
		case "ctrl+r":
			m.cursorMode++
			if m.cursorMode > cursor.CursorHide {
				m.cursorMode = cursor.CursorBlink
			}
			var cmds []tea.Cmd
			for key, ti := range m.textInputs {
				cmds = append(cmds, ti.Cursor.SetMode(m.cursorMode))
				m.textInputs[key] = ti
			}
			return m, tea.Batch(cmds...)

		// Toggle a boolean field when space is pressed
		case " ":
			if m.focusIndex < len(m.fields) {
				f := m.fields[m.focusIndex]
				if f.kind == "toggle" {
					m.toggles[f.key] = !m.toggles[f.key]
					return m, nil
				}
			}

		// Navigate between fields
		case "tab", "shift+tab", "enter", "up", "down":
			s := msg.String()

			// Submit button focused and enter pressed → submit.
			if s == "enter" && m.focusIndex == len(m.fields) {
				m.submitted = true
				return m, tea.Quit
			}

			// Toggle on enter for toggle fields.
			if s == "enter" && m.focusIndex < len(m.fields) {
				f := m.fields[m.focusIndex]
				if f.kind == "toggle" {
					m.toggles[f.key] = !m.toggles[f.key]
					return m, nil
				}
			}

			// Cycle focus index.
			if s == "up" || s == "shift+tab" {
				m.focusIndex--
			} else {
				m.focusIndex++
			}

			total := m.totalItems()
			if m.focusIndex >= total {
				m.focusIndex = 0
			} else if m.focusIndex < 0 {
				m.focusIndex = total - 1
			}

			m.applyFocus()
			return m, nil
		}
	}

	// Forward to text inputs for character input and blinking.
	cmd := m.updateInputs(msg)
	return m, cmd
}

func (m *Model) updateInputs(msg tea.Msg) tea.Cmd {
	var cmds []tea.Cmd
	for key, ti := range m.textInputs {
		var cmd tea.Cmd
		ti, cmd = ti.Update(msg)
		m.textInputs[key] = ti
		cmds = append(cmds, cmd)
	}
	return tea.Batch(cmds...)
}
