package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

// model holds the application state
type model struct {
	message string
}

// Init runs on startup - we don't need anything yet
func (m model) Init() tea.Cmd {
	return nil
}

// Update handles input and updates state
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

// View renders the UI
func (m model) View() string {
	return fmt.Sprintf("\n  %s\n\n  Press q to quit.\n", m.message)
}

func main() {
	m := model{message: "shellf - know your shell, know yourself"}
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
