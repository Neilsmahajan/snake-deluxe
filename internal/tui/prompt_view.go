package tui

import (
	"fmt"
	"strings"
)

func (m Model) View() string {
	if len(m.fields) == 0 {
		return "No settings to configure. Starting game...\n"
	}

	var b strings.Builder

	b.WriteString(helpStyle.Render("Configure game settings") + "\n\n")

	for i, f := range m.fields {
		focused := i == m.focusIndex
		switch f.kind {
		case "text":
			ti := m.textInputs[f.key]
			if focused {
				b.WriteString(focusedStyle.Render(f.label + ": "))
			} else {
				b.WriteString(blurredStyle.Render(f.label + ": "))
			}
			b.WriteString(ti.View())
		case "toggle":
			val := m.toggles[f.key]
			indicator := "○"
			if val {
				indicator = "●"
			}
			label := fmt.Sprintf("%s %s", indicator, f.label)
			if focused {
				b.WriteString(focusedStyle.Render(label))
			} else {
				b.WriteString(noStyle.Render(label))
			}
		}
		b.WriteRune('\n')
	}

	button := &blurredButton
	if m.focusIndex == len(m.fields) {
		button = &focusedButton
	}
	fmt.Fprintf(&b, "\n%s\n\n", *button)

	b.WriteString(helpStyle.Render("tab/shift+tab: navigate • space/enter: toggle • enter on submit: confirm • esc: cancel"))

	return b.String()
}
