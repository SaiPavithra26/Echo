package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"echo-client-tui/ui"
)

func main() {
	theme := ui.LoadTheme("config/theme.conf")
	login := ui.NewLoginModel(theme)

	p := tea.NewProgram(login, tea.WithAltScreen())
	p.Run()
}
