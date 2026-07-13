package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"drift/internal/ui"
)

func main() {
	p := tea.NewProgram(ui.NewRootModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running DRIFT: %v\n", err)
		os.Exit(1)
	}
}
