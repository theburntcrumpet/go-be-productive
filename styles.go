package main

import "github.com/charmbracelet/lipgloss"

var (
	colorPrimary  = lipgloss.Color("#CBA6F7") // mauve
	colorAccent   = lipgloss.Color("#89DCEB") // sky
	colorGreen    = lipgloss.Color("#A6E3A1") // green
	colorRed      = lipgloss.Color("#F38BA8") // red
	colorYellow   = lipgloss.Color("#F9E2AF") // yellow
	colorPeach    = lipgloss.Color("#FAB387") // peach
	colorText     = lipgloss.Color("#CDD6F4") // text
	colorSubtext  = lipgloss.Color("#A6ADC8") // subtext1
	colorMuted    = lipgloss.Color("#585B70") // surface2
	colorSurface  = lipgloss.Color("#313244") // surface0
	colorBase     = lipgloss.Color("#1E1E2E") // base
	colorMantle   = lipgloss.Color("#181825") // mantle
	colorOverlay  = lipgloss.Color("#45475A") // overlay0

	// Layout styles
	appBorderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorPrimary)

	titleStyle = lipgloss.NewStyle().
			Foreground(colorPrimary).
			Bold(true).
			Padding(0, 1)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(colorSubtext).
			Italic(true)

	paneTitleStyle = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true).
			Padding(0, 1)

	paneTitleActiveStyle = lipgloss.NewStyle().
				Foreground(colorPrimary).
				Bold(true).
				Underline(true).
				Padding(0, 1)

	paneBorderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorMuted)

	paneBorderActiveStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorPrimary)

	// Timer styles
	timerDisplayStyle = lipgloss.NewStyle().
				Foreground(colorText).
				Bold(true)

	timerRunningStyle = lipgloss.NewStyle().
				Foreground(colorGreen).
				Bold(true)

	timerFinishedStyle = lipgloss.NewStyle().
				Foreground(colorRed).
				Bold(true).
				Blink(true)

	timerPausedStyle = lipgloss.NewStyle().
				Foreground(colorYellow).
				Bold(true)

	progressFilledStyle = lipgloss.NewStyle().Foreground(colorPrimary)
	progressEmptyStyle  = lipgloss.NewStyle().Foreground(colorMuted)

	statusRunningStyle = lipgloss.NewStyle().
				Foreground(colorGreen).
				Bold(true)

	statusPausedStyle = lipgloss.NewStyle().
				Foreground(colorYellow).
				Bold(true)

	statusIdleStyle = lipgloss.NewStyle().
			Foreground(colorSubtext)

	statusFinishedStyle = lipgloss.NewStyle().
				Foreground(colorRed).
				Bold(true)

	// Task styles
	taskDoneStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			Strikethrough(true)

	taskPendingStyle = lipgloss.NewStyle().
				Foreground(colorText)

	taskSelectedStyle = lipgloss.NewStyle().
				Foreground(colorPrimary).
				Bold(true)

	taskSelectedDoneStyle = lipgloss.NewStyle().
				Foreground(colorMuted).
				Strikethrough(true)

	checkboxDone = lipgloss.NewStyle().Foreground(colorGreen).Render("✓")
	checkboxTodo = lipgloss.NewStyle().Foreground(colorSubtext).Render("○")

	// Keybinding help styles
	helpKeyStyle = lipgloss.NewStyle().
			Foreground(colorPrimary).
			Bold(true)

	helpDescStyle = lipgloss.NewStyle().
			Foreground(colorSubtext)

	helpSepStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			SetString("·")

	// Input styles
	inputLabelStyle = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true)

	inputHintStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			Italic(true)

	// Session prompt styles
	promptBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorPrimary).
			Padding(1, 3)

	promptTitleStyle = lipgloss.NewStyle().
				Foreground(colorPrimary).
				Bold(true).
				Align(lipgloss.Center)

	promptBodyStyle = lipgloss.NewStyle().
				Foreground(colorText).
				Align(lipgloss.Center)

	promptOptionStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorMuted).
				Foreground(colorSubtext).
				Padding(0, 2)

	promptOptionSelectedStyle = lipgloss.NewStyle().
					Border(lipgloss.RoundedBorder()).
					BorderForeground(colorPrimary).
					Foreground(colorPrimary).
					Bold(true).
					Padding(0, 2)

	// Notification style
	notifStyle = lipgloss.NewStyle().
			Foreground(colorYellow).
			Bold(true).
			Align(lipgloss.Center)

	notifSuccessStyle = lipgloss.NewStyle().
				Foreground(colorGreen).
				Bold(true).
				Align(lipgloss.Center)

	// Count badge
	countStyle = lipgloss.NewStyle().
			Foreground(colorPeach).
			Bold(true)
)
