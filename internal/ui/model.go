package ui

import (
	tea "github.com/charmbracelet/bubbletea"
	"drift/internal/game"
	"drift/internal/ui/screens/boot"
	"drift/internal/ui/screens/game"
	"drift/internal/ui/screens/menu"
)

type state int

const (
	stateBoot state = iota
	stateMenu
	stateGame // To be implemented
)

type RootModel struct {
	width     int
	height    int
	state     state
	
	gameState *game.State

	bootModel boot.Model
	menuModel menu.Model
	gameModel gameui.Model
}

func NewRootModel() RootModel {
	gameState := game.NewState()
	return RootModel{
		state:     stateBoot,
		gameState: gameState,
		bootModel: boot.New(),
		menuModel: menu.New(),
		gameModel: gameui.New(gameState),
	}
}

func (m RootModel) Init() tea.Cmd {
	return tea.Batch(
		tea.EnterAltScreen,
		m.bootModel.Init(),
	)
}

func (m RootModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		
		// Pass to sub-models
		var bm tea.Model
		bm, cmd = m.bootModel.Update(msg)
		m.bootModel = bm.(boot.Model)
		cmds = append(cmds, cmd)
		
		var mm tea.Model
		mm, cmd = m.menuModel.Update(msg)
		m.menuModel = mm.(menu.Model)
		cmds = append(cmds, cmd)
		
		return m, tea.Batch(cmds...)

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		
	case boot.BootCompleteMsg:
		m.state = stateMenu
		return m, m.menuModel.Init()
		
	case menu.MenuSelectedMsg:
		if msg.Selection == menu.QuitGame {
			return m, tea.Quit
		} else if msg.Selection == menu.StartGame {
			m.state = stateGame
			return m, m.gameModel.Init()
		}
	}

	// Route msg to the active screen
	switch m.state {
	case stateBoot:
		var bm tea.Model
		bm, cmd = m.bootModel.Update(msg)
		m.bootModel = bm.(boot.Model)
		cmds = append(cmds, cmd)
		
	case stateMenu:
		var mm tea.Model
		mm, cmd = m.menuModel.Update(msg)
		m.menuModel = mm.(menu.Model)
		cmds = append(cmds, cmd)
		
	case stateGame:
		var gm tea.Model
		gm, cmd = m.gameModel.Update(msg)
		m.gameModel = gm.(gameui.Model)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m RootModel) View() string {
	switch m.state {
	case stateBoot:
		return m.bootModel.View()
	case stateMenu:
		return m.menuModel.View()
	case stateGame:
		return m.gameModel.View()
	default:
		return "Unknown state"
	}
}
