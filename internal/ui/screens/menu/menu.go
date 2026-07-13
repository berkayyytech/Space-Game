package menu

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"drift/internal/ui/styles"
)

type MenuSelection string

const (
	StartGame MenuSelection = "START"
	LoadGame  MenuSelection = "LOAD"
	Settings  MenuSelection = "SETTINGS"
	QuitGame  MenuSelection = "QUIT"
)

type MenuSelectedMsg struct {
	Selection MenuSelection
}

type Model struct {
	width    int
	height   int
	choices  []MenuSelection
	cursor   int
}

var (
	titleText = `
██████╗ ██████╗ ██╗███████╗████████╗
██╔══██╗██╔══██╗██║██╔════╝╚══██╔══╝
██║  ██║██████╔╝██║█████╗     ██║   
██║  ██║██╔══██╗██║██╔══╝     ██║   
██████╔╝██║  ██║██║██║        ██║   
╚═════╝ ╚═╝  ╚═╝╚═╝╚═╝        ╚═╝   
`
	titleStyle = lipgloss.NewStyle().
		Foreground(styles.ColorPrimary).
		Bold(true)

	taglineStyle = lipgloss.NewStyle().
		Foreground(styles.ColorMuted).
		Italic(true).
		MarginBottom(2)

	itemStyle = lipgloss.NewStyle().
		PaddingLeft(2).
		Foreground(styles.ColorText)

	selectedItemStyle = lipgloss.NewStyle().
		PaddingLeft(2).
		Foreground(styles.ColorSecondary).
		Bold(true).
		Border(lipgloss.NormalBorder(), false, false, false, true).
		BorderForeground(styles.ColorSecondary).
		PaddingLeft(1)
)

func New() Model {
	return Model{
		choices: []MenuSelection{StartGame, LoadGame, Settings, QuitGame},
		cursor:  0,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "enter", " ":
			return m, func() tea.Msg {
				return MenuSelectedMsg{Selection: m.choices[m.cursor]}
			}
		}
	}

	return m, nil
}

func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}

	var b strings.Builder
	
	// Title and Tagline
	b.WriteString(titleStyle.Render(titleText) + "\n")
	b.WriteString(taglineStyle.Render("\"Lost between the stars. Every jump is a gamble.\"") + "\n\n")

	// Menu options
	for i, choice := range m.choices {
		label := string(choice)
		if i == m.cursor {
			b.WriteString(selectedItemStyle.Render(label) + "\n")
		} else {
			b.WriteString(itemStyle.Render(label) + "\n")
		}
	}

	content := b.String()
	
	// Center vertically and horizontally
	return lipgloss.Place(m.width, m.height,
		lipgloss.Center, lipgloss.Center,
		content,
	)
}
