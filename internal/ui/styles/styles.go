package styles

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	ColorPrimary   = lipgloss.Color("#00E5FF") // Cyan
	ColorSecondary = lipgloss.Color("#FF0055") // Neon Pink
	ColorWarning   = lipgloss.Color("#FFD500") // Yellow
	ColorDanger    = lipgloss.Color("#FF3333") // Red
	ColorText      = lipgloss.Color("#E0E0E0") // Light Grey
	ColorMuted     = lipgloss.Color("#606060") // Dark Grey
	ColorBg        = lipgloss.Color("#050505") // Very dark background

	// Typography
	TitleStyle = lipgloss.NewStyle().
			Foreground(ColorPrimary).
			Bold(true).
			MarginBottom(1)

	TextStyle = lipgloss.NewStyle().
			Foreground(ColorText)

	MutedStyle = lipgloss.NewStyle().
			Foreground(ColorMuted)

	WarningStyle = lipgloss.NewStyle().
			Foreground(ColorWarning)

	PrimaryStyle = lipgloss.NewStyle().
			Foreground(ColorPrimary)

	HighlightStyle = lipgloss.NewStyle().
			Foreground(ColorSecondary).
			Bold(true)

	// Layout
	ContainerStyle = lipgloss.NewStyle().
			Padding(1, 2).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorMuted)

	ActiveContainerStyle = ContainerStyle.Copy().
				BorderForeground(ColorPrimary)
)
