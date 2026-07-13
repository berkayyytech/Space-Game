package gameui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"drift/internal/game"
	"drift/internal/ui/styles"
)

type Tab int

const (
	TabBridge Tab = iota
	TabNav
	TabCrew
	TabCargo
)

type Model struct {
	width      int
	height     int
	state      *game.State
	log        []string
	activeTab  Tab
	navCursorX int
	navCursorY int
}

func New(state *game.State) Model {
	return Model{
		state:      state,
		activeTab:  TabBridge,
		navCursorX: state.Galaxy.CurrentSector.Width / 2,
		navCursorY: state.Galaxy.CurrentSector.Height / 2,
		log: []string{
			"> PROXIMITY WARNING: Unknown debris field detected.",
			"> COMMS: Unidentified repeating signal on frequency 194.2.",
			"> SYS: Bridge interface initialized.",
		},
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
		case "esc":
			// Handled by root model
		case "tab", "l":
			m.activeTab = (m.activeTab + 1) % 4
		case "shift+tab", "h":
			m.activeTab--
			if m.activeTab < 0 {
				m.activeTab = 3
			}
		case "right":
			if m.activeTab == TabNav && m.navCursorX < m.state.Galaxy.CurrentSector.Width-1 {
				m.navCursorX++
			} else {
				m.activeTab = (m.activeTab + 1) % 4
			}
		case "left":
			if m.activeTab == TabNav && m.navCursorX > 0 {
				m.navCursorX--
			} else {
				m.activeTab--
				if m.activeTab < 0 {
					m.activeTab = 3
				}
			}
		case "up", "k":
			if m.activeTab == TabNav && m.navCursorY > 0 {
				m.navCursorY--
			}
		case "down", "j":
			if m.activeTab == TabNav && m.navCursorY < m.state.Galaxy.CurrentSector.Height-1 {
				m.navCursorY++
			}
		case "enter", " ":
			if m.activeTab == TabNav {
				ent := m.state.Galaxy.CurrentSector.GetEntityAt(m.navCursorX, m.navCursorY)
				if m.state.Ship.Fuel >= 10 {
					m.state.Ship.Fuel -= 10
					m.state.Galaxy.CurrentSector.MovePlayer(m.navCursorX, m.navCursorY)
					
					destName := "Empty Space"
					if ent != nil {
						destName = ent.Name
						m.state.Galaxy.CurrentPlanet = destName
					} else {
						m.state.Galaxy.CurrentPlanet = "Deep Space"
					}
					
					m.log = append(m.log, fmt.Sprintf("> WARP: Jumped to %s. Fuel -10.", destName))
					if len(m.log) > 5 { m.log = m.log[1:] }
				} else {
					m.log = append(m.log, "> ERROR: Insufficient fuel for warp jump.")
					if len(m.log) > 5 { m.log = m.log[1:] }
				}
			}
		case "s":
			if m.activeTab == TabBridge && m.state.ActiveEvent == nil {
				evt := game.GenerateRandomEvent()
				m.state.ActiveEvent = &evt
				m.log = append(m.log, "> SENSOR SWEEP: Anomaly detected.")
				if len(m.log) > 5 {
					m.log = m.log[1:]
				}
			}
		case "1", "2", "3", "4":
			if m.activeTab == TabBridge && m.state.ActiveEvent != nil {
				idx := int(msg.String()[0] - '1')
				if idx >= 0 && idx < len(m.state.ActiveEvent.Options) {
					// Apply effect
					resultLog := m.state.ActiveEvent.Options[idx].Effect(m.state)
					m.log = append(m.log, "> EVENT RESOLVED: "+resultLog)
					if len(m.log) > 5 {
						m.log = m.log[1:]
					}
					m.state.ActiveEvent = nil
				}
			}
		}
	}
	return m, nil
}

func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}

	header := styles.TitleStyle.Render(fmt.Sprintf("=== %s ===", strings.ToUpper(m.state.Ship.Name)))
	
	// Create Tab Bar
	tabs := []string{"[1] BRIDGE", "[2] NAVIGATION", "[3] CREW", "[4] CARGO"}
	var renderedTabs []string
	for i, t := range tabs {
		if i == int(m.activeTab) {
			renderedTabs = append(renderedTabs, styles.HighlightStyle.Render(t))
		} else {
			renderedTabs = append(renderedTabs, styles.TextStyle.Render(t))
		}
	}
	tabBar := lipgloss.JoinHorizontal(lipgloss.Top, strings.Join(renderedTabs, "   "))

	var content string

	switch m.activeTab {
	case TabBridge:
		content = m.viewBridge()
	case TabNav:
		content = m.viewNav()
	case TabCrew:
		content = m.viewCrew()
	case TabCargo:
		content = m.viewCargo()
	}

	// Create Log/Comms Panel
	var logBuilder strings.Builder
	for _, l := range m.log {
		logBuilder.WriteString(styles.MutedStyle.Render(l) + "\n")
	}
	logPanel := styles.ContainerStyle.
		Width(m.width - 4).
		Height(6).
		Render(styles.PrimaryStyle.Render("COMMS & LOGS") + "\n" + logBuilder.String())

	// Combine all
	layout := lipgloss.JoinVertical(lipgloss.Left, header, tabBar+"\n", content, logPanel)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, layout)
}

func (m Model) viewBridge() string {
	// Create Ship Status Panel
	statusContent := fmt.Sprintf(`
[ HULL INTEGRITY ]
 %.0f / %.0f

[ FUEL RESERVES ]
 %.0f / %.0f

[ OXYGEN LEVEL ]
 %.1f%%

[ REACTOR ]
 %s
`, m.state.Ship.Hull, m.state.Ship.MaxHull, 
m.state.Ship.Fuel, m.state.Ship.MaxFuel, 
m.state.Ship.OxygenReserves, m.state.Ship.ReactorStatus)

	statusPanel := styles.ContainerStyle.
		Width(m.width/3 - 2).
		Height(m.height - 15).
		Render(styles.PrimaryStyle.Render("SYSTEM STATUS") + "\n" + statusContent)

	// Create Action Panel
	var actionContent string
	
	if m.state.ActiveEvent != nil {
		evt := m.state.ActiveEvent
		actionContent = styles.WarningStyle.Render(evt.Title) + "\n\n" +
			styles.TextStyle.Render(evt.Description) + "\n\n"
		
		for i, opt := range evt.Options {
			actionContent += fmt.Sprintf("[%d] %s\n", i+1, opt.Text)
		}
		actionContent += "\nAwaiting decision..."
	} else {
		actionContent = "BRIDGE CONTROLS ONLINE.\n\n" +
			"[S] Scan Sector\n\n" +
			"Awaiting Commander input."
	}

	actionPanel := styles.ContainerStyle.
		Width((m.width*2)/3 - 2).
		Height(m.height - 15).
		Render(styles.WarningStyle.Render("COMMAND") + "\n\n" + actionContent)

	return lipgloss.JoinHorizontal(lipgloss.Top, statusPanel, actionPanel)
}

func (m Model) viewNav() string {
	targetInfo := "Deep Space"
	ent := m.state.Galaxy.CurrentSector.GetEntityAt(m.navCursorX, m.navCursorY)
	if ent != nil {
		targetInfo = ent.Name
	}
	if m.navCursorX == m.state.Galaxy.CurrentSector.Width/2 && m.navCursorY == m.state.Galaxy.CurrentSector.Height/2 {
		// Just a heuristic for player location right now, we could check MovePlayer
	}

	navContent := fmt.Sprintf(`
CURRENT SECTOR: %s
LOCAL ORBIT: %s

[ SENSOR MAP ] TARGET: %s (Press ENTER to warp - 10 Fuel)
%s
`, m.state.Galaxy.CurrentSystem, m.state.Galaxy.CurrentPlanet, targetInfo, m.state.Galaxy.CurrentSector.RenderMap(m.navCursorX, m.navCursorY))

	return styles.ContainerStyle.
		Width(m.width - 4).
		Height(m.height - 15).
		Render(styles.WarningStyle.Render("NAVIGATION") + "\n" + navContent)
}

func (m Model) viewCrew() string {
	var b strings.Builder
	b.WriteString(styles.PrimaryStyle.Render("CREW ROSTER") + "\n\n")
	
	// Add player as Commander
	b.WriteString(fmt.Sprintf("%-12s | %-16s | HP: %3.0f%% | Morale: 100%%\n", 
		styles.WarningStyle.Render("Commander"), m.state.Player.Name, 100.0))
	b.WriteString(strings.Repeat("-", 60) + "\n")

	for _, c := range m.state.Crew {
		healthColor := styles.TextStyle
		if c.Health < 50 {
			healthColor = styles.WarningStyle
		}
		
		moraleColor := styles.TextStyle
		if c.Morale < 50 {
			moraleColor = styles.WarningStyle
		}

		row := fmt.Sprintf("%-12s | %-16s | HP: %s%% | Morale: %s%%\n",
			c.Role, c.Name, 
			healthColor.Render(fmt.Sprintf("%3.0f", c.Health)),
			moraleColor.Render(fmt.Sprintf("%3.0f", c.Morale)))
		
		b.WriteString(row)
	}

	return styles.ContainerStyle.
		Width(m.width - 4).
		Height(m.height - 15).
		Render(b.String())
}

func (m Model) viewCargo() string {
	var b strings.Builder
	b.WriteString(styles.PrimaryStyle.Render("CARGO HOLD") + "\n\n")
	b.WriteString(fmt.Sprintf("Credits: %d\n", m.state.Player.Credits))
	
	cargo := &m.state.Ship.Cargo
	b.WriteString(fmt.Sprintf("Capacity: %d / %d slots used\n\n", cargo.CurrentLoad, cargo.Capacity))
	
	b.WriteString(fmt.Sprintf("%-20s | %-10s | %-5s\n", "Item", "Category", "Qty"))
	b.WriteString(strings.Repeat("-", 45) + "\n")

	if len(cargo.Slots) == 0 {
		b.WriteString(styles.MutedStyle.Render("Cargo hold is empty.\n"))
	} else {
		for _, slot := range cargo.Slots {
			b.WriteString(fmt.Sprintf("%-20s | %-10s | %-5d\n", 
				slot.Item.Name, slot.Item.Category, slot.Quantity))
		}
	}

	return styles.ContainerStyle.
		Width(m.width - 4).
		Height(m.height - 15).
		Render(b.String())
}
