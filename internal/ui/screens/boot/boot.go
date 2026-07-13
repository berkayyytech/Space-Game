package boot

import (
	"math/rand"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"drift/internal/ui/styles"
)

type BootCompleteMsg struct{}

type tickMsg time.Time

type Model struct {
	width    int
	height   int
	lines    []string
	progress int
	done     bool
}

var bootSequence = []string{
	"INIT Helios Expanse OS v9.4.2",
	"LOADING kernel modules...",
	"OK",
	"MOUNTING encrypted volumes...",
	"OK",
	"CHECKING life support systems...",
	"WARNING: Oxygen reserves at 87%",
	"CHECKING reactor core...",
	"STABLE",
	"INITIALIZING Slipstream drive...",
	"ERROR: Calibration required",
	"CONNECTING to neural link...",
	"CONNECTED",
	" ",
	"Welcome to ISS Horizon.",
}

func New() Model {
	return Model{
		lines:    make([]string, 0),
		progress: 0,
	}
}

func (m Model) Init() tea.Cmd {
	return tickCmd()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tickMsg:
		if m.progress < len(bootSequence) {
			m.lines = append(m.lines, bootSequence[m.progress])
			m.progress++
			
			// Variable delay for realism
			delay := time.Millisecond * time.Duration(rand.Intn(150)+50)
			if m.progress == len(bootSequence)-1 {
				delay = time.Millisecond * 1000 // Pause before welcome
			}
			
			return m, tea.Tick(delay, func(t time.Time) tea.Msg {
				return tickMsg(t)
			})
		}
		
		if !m.done {
			m.done = true
			return m, tea.Sequence(
				tea.Tick(time.Second*2, func(t time.Time) tea.Msg {
					return BootCompleteMsg{}
				}),
			)
		}
		
	case BootCompleteMsg:
		return m, func() tea.Msg { return BootCompleteMsg{} }
	}

	return m, nil
}

func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}

	var b strings.Builder
	for _, l := range m.lines {
		if strings.HasPrefix(l, "ERROR") || strings.HasPrefix(l, "WARNING") {
			b.WriteString(styles.WarningStyle.Render(l) + "\n")
		} else if strings.HasPrefix(l, "INIT") || strings.HasPrefix(l, "Welcome") {
			b.WriteString(styles.PrimaryStyle.Render(l) + "\n")
		} else {
			b.WriteString(styles.MutedStyle.Render(l) + "\n")
		}
	}

	// Bottom align the text
	renderedLines := strings.Split(b.String(), "\n")
	padLines := m.height - len(renderedLines)
	if padLines < 0 {
		padLines = 0
	}
	
	padding := strings.Repeat("\n", padLines)
	
	return padding + b.String()
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Millisecond*200, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}
