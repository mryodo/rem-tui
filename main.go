package main

import (
	"fmt"
	"os"
	tea "charm.land/bubbletea/v2"
)

// Model represents the state of the application
type model struct {
	choices    []string
	cursor     int
	selected   map[int]struct{}
	terminal   tea.Terminal
	commands   []tea.Cmd
	messages   []tea.Msg
}

// initialModel returns the initial state of the application
func initialModel() model {
	return model{
		choices: []string{"Buy carrots", "Buy celery", "Buy kohlrabi"},
		selected: make(map[int]struct{}),
	}
}

// Init returns the initial command to run
func (m model) Init() tea.Cmd {
	// Enable synchronized output (Mode 2026) for modern terminals
	if m.terminal.SupportsMode2026() {
		return tea.EnableMode2026()
	}
	return nil
}

// Update handles messages and updates the model
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "enter", "space":
			_, ok := m.selected[m.cursor]
			if ok {
				delete(m.selected, m.cursor)
			} else {
				m.selected[m.cursor] = struct{}{}
			}
		}
	}
	return m, nil
}

// View renders the UI based on the current model
func (m model) View() tea.View {
	s := "What should we buy at the market?\n\n"
	for i, choice := range m.choices {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}
		checked := " "
		if _, ok := m.selected[i]; ok {
			checked = "x"
		}
		s += fmt.Sprintf("%s [%s] %s\n", cursor, checked, choice)
	}
	s += "\nPress q to quit.\n"
	return tea.NewView(s)
}

func main() {
	// Create a new program with the initial model
	p := tea.NewProgram(initialModel())
	// Run the program and handle any errors
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}

