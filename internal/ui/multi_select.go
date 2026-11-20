package ui

import (
	"errors"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

// ErrSelectionCanceled is returned by MultiChoose when the user cancels with Esc or Ctrl+C.
var ErrSelectionCanceled = errors.New("selection canceled")

type multiChooseModel struct {
	title    string
	options  []string
	selected []bool
	cursor   int
	quitting bool
	canceled bool
}

func (m multiChooseModel) Init() tea.Cmd {
	return nil
}

func (m multiChooseModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if len(m.options) == 0 {
		if keyMsg, ok := msg.(tea.KeyMsg); ok && (keyMsg.String() == "ctrl+c" || keyMsg.String() == "esc") {
			m.canceled = true
		}
		m.quitting = true
		return m, tea.Quit
	}

	if m.cursor < 0 {
		m.cursor = 0
	} else if m.cursor >= len(m.options) {
		m.cursor = len(m.options) - 1
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			} else {
				m.cursor = len(m.options) - 1
			}
		case "down", "j":
			if m.cursor < len(m.options)-1 {
				m.cursor++
			} else {
				m.cursor = 0
			}
		case " ":
			if m.cursor >= 0 && m.cursor < len(m.selected) {
				m.selected[m.cursor] = !m.selected[m.cursor]
			}
		case "enter":
			m.quitting = true
			return m, tea.Quit
		case "ctrl+c", "esc":
			m.canceled = true
			m.quitting = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m multiChooseModel) View() string {
	if m.quitting {
		return ""
	}
	s := ""
	if m.title != "" {
		s += titleStyle.Render(m.title) + "\n\n"
	}
	for i, opt := range m.options {
		cursorStr := "  "
		if i == m.cursor {
			cursorStr = "> "
		}

		checkedStr := "[ ]"
		if i < len(m.selected) && m.selected[i] {
			checkedStr = "[x]"
		}

		line := fmt.Sprintf("%s%s %s", cursorStr, checkedStr, opt)
		if i == m.cursor {
			s += selectedItemStyle.Render(line) + "\n"
		} else {
			s += itemStyle.Render(line) + "\n"
		}
	}
	s += timeoutStyle.Render("\n(Press <space> to toggle, <enter> to confirm, <esc> to cancel)") + "\n"
	return s
}

func newMultiChooseModel(title string, options []string, preselected []bool, initialCursor int) multiChooseModel {
	selected := make([]bool, len(options))
	copy(selected, preselected)

	if initialCursor < 0 || initialCursor >= len(options) {
		initialCursor = 0
	}

	return multiChooseModel{
		title:    title,
		options:  options,
		selected: selected,
		cursor:   initialCursor,
	}
}

// MultiChoose displays a list of options allowing multi-selection using space, and returns a boolean slice of selections.
func MultiChoose(title string, options []string, preselected []bool, initialCursor int) ([]bool, error) {
	if len(options) == 0 {
		return nil, fmt.Errorf("no options provided")
	}
	if !isInteractiveTTY() {
		return nil, ErrNonInteractiveTTY
	}

	m := newMultiChooseModel(title, options, preselected, initialCursor)

	p := tea.NewProgram(m)
	finalModel, err := p.Run()
	if err != nil {
		return nil, err
	}

	fm := finalModel.(multiChooseModel)
	if fm.canceled {
		return nil, ErrSelectionCanceled
	}

	return fm.selected, nil
}
