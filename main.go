package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ---------------------------------------------------------------------------
// State enums
// ---------------------------------------------------------------------------

type appState int

const (
	stateSessionPrompt appState = iota
	stateNormal
	stateAddingTask
	stateSettingTimer
)

type activePane int

const (
	paneTimer activePane = iota
	paneTasks
)

// ---------------------------------------------------------------------------
// Tick message
// ---------------------------------------------------------------------------

type tickMsg time.Time

func doTick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// ---------------------------------------------------------------------------
// Model
// ---------------------------------------------------------------------------

type model struct {
	state  appState
	pane   activePane
	width  int
	height int

	// Timer
	timerDuration  time.Duration
	timerRemaining time.Duration
	timerRunning   bool
	timerFinished  bool

	// Tasks
	tasks  []Task
	cursor int
	nextID int

	// Text input (shared for add-task / set-timer)
	input textinput.Model

	// Session prompt
	promptSel int // 0=carry over, 1=start fresh
	prevTasks []Task

	// Sound
	soundEnabled bool

	// Notification banner
	notification string
	notifTicks   int
	notifSuccess bool
}

// ---------------------------------------------------------------------------
// Init
// ---------------------------------------------------------------------------

func initialModel() model {
	ti := textinput.New()
	ti.CharLimit = 120

	session, err := loadSession()

	m := model{
		timerDuration:  25 * time.Minute,
		timerRemaining: 25 * time.Minute,
		input:          ti,
		nextID:         1,
		soundEnabled:   true,
	}

	if err == nil && session != nil && len(session.Tasks) > 0 {
		m.prevTasks = session.Tasks
		m.state = stateSessionPrompt
		// Figure out next ID
		for _, t := range session.Tasks {
			if t.ID >= m.nextID {
				m.nextID = t.ID + 1
			}
		}
	} else {
		m.state = stateNormal
	}

	return m
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

// ---------------------------------------------------------------------------
// Update
// ---------------------------------------------------------------------------

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tickMsg:
		// Always decrement notification countdown when ticking
		if m.notifTicks > 0 {
			m.notifTicks--
			if m.notifTicks == 0 {
				m.notification = ""
			}
		}
		if m.timerRunning && m.timerRemaining > 0 {
			m.timerRemaining -= time.Second
			if m.timerRemaining <= 0 {
				m.timerRemaining = 0
				m.timerRunning = false
				m.timerFinished = true
				m.setNotif("  Timer complete! Great work! ", true)
				return m, tea.Batch(doTick(), playSoundCmd(m.soundEnabled))
			}
			return m, doTick()
		}
		// Keep ticking if notification is still active (so it clears)
		if m.notifTicks > 0 {
			return m, doTick()
		}
		return m, nil

	case tea.KeyMsg:
		switch m.state {
		case stateSessionPrompt:
			return m.updateSessionPrompt(msg)
		case stateAddingTask:
			return m.updateAddingTask(msg)
		case stateSettingTimer:
			return m.updateSettingTimer(msg)
		default:
			return m.updateNormal(msg)
		}
	}

	return m, nil
}

// updateSessionPrompt handles input on the session prompt screen.
func (m model) updateSessionPrompt(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "left", "h":
		m.promptSel = 0
	case "right", "l":
		m.promptSel = 1
	case "tab":
		m.promptSel = 1 - m.promptSel
	case "c":
		m.promptSel = 0
		return m.confirmSessionPrompt()
	case "s":
		m.promptSel = 1
		return m.confirmSessionPrompt()
	case "enter":
		return m.confirmSessionPrompt()
	case "ctrl+c", "q":
		return m, tea.Quit
	}
	return m, nil
}

func (m model) confirmSessionPrompt() (tea.Model, tea.Cmd) {
	if m.promptSel == 0 {
		// Carry over all tasks
		m.tasks = m.prevTasks
		m.setNotif(fmt.Sprintf(" Carried over %d tasks ", len(m.tasks)), true)
	} else {
		// Start fresh - discard previous tasks
		m.tasks = nil
		_ = clearSession()
		m.setNotif(" Starting fresh! ", true)
	}
	m.prevTasks = nil
	m.state = stateNormal
	return m, doTick()
}

// updateNormal handles input during normal (timer + tasks) operation.
func (m model) updateNormal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		_ = saveSession(m.tasks)
		return m, tea.Quit

	case "tab":
		if m.pane == paneTimer {
			m.pane = paneTasks
		} else {
			m.pane = paneTimer
		}

	// --- Timer pane keys ---
	case " ":
		if m.pane == paneTimer {
			return m.toggleTimer()
		}
		// Tasks pane: toggle task done
		if m.pane == paneTasks && len(m.tasks) > 0 {
			m.tasks[m.cursor].Done = !m.tasks[m.cursor].Done
			_ = saveSession(m.tasks)
		}

	case "r":
		if m.pane == paneTimer {
			m.timerRunning = false
			m.timerFinished = false
			m.timerRemaining = m.timerDuration
		}

	case "t":
		if m.pane == paneTimer {
			m.input.Placeholder = "e.g. 25m, 5m30s, 1h"
			m.input.SetValue("")
			m.input.Focus()
			m.state = stateSettingTimer
		}

	// --- Tasks pane keys ---
	case "up", "k":
		if m.pane == paneTasks && m.cursor > 0 {
			m.cursor--
		}

	case "down", "j":
		if m.pane == paneTasks && m.cursor < len(m.tasks)-1 {
			m.cursor++
		}

	case "a":
		m.input.Placeholder = "Task description…"
		m.input.SetValue("")
		m.input.Focus()
		m.state = stateAddingTask

	case "d", "backspace":
		if m.pane == paneTasks && len(m.tasks) > 0 {
			m.tasks = append(m.tasks[:m.cursor], m.tasks[m.cursor+1:]...)
			if m.cursor > 0 && m.cursor >= len(m.tasks) {
				m.cursor = len(m.tasks) - 1
			}
			_ = saveSession(m.tasks)
		}

	case "D":
		// Clear all completed tasks
		if m.pane == paneTasks {
			kept := m.tasks[:0]
			for _, t := range m.tasks {
				if !t.Done {
					kept = append(kept, t)
				}
			}
			removed := len(m.tasks) - len(kept)
			m.tasks = kept
			if m.cursor >= len(m.tasks) {
				m.cursor = max(0, len(m.tasks)-1)
			}
			_ = saveSession(m.tasks)
			if removed > 0 {
				m.setNotif(fmt.Sprintf(" Cleared %d completed tasks ", removed), true)
				return m, doTick()
			}
		}

	case "m":
		m.soundEnabled = !m.soundEnabled
		if m.soundEnabled {
			m.setNotif(" Sound on ", true)
		} else {
			m.setNotif(" Sound off ", false)
		}
		return m, doTick()
	}

	return m, nil
}

func (m model) toggleTimer() (tea.Model, tea.Cmd) {
	if m.timerFinished {
		// Reset on space if finished
		m.timerRunning = false
		m.timerFinished = false
		m.timerRemaining = m.timerDuration
		return m, nil
	}
	m.timerRunning = !m.timerRunning
	if m.timerRunning {
		return m, doTick()
	}
	return m, nil
}

func (m model) updateAddingTask(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg.String() {
	case "enter":
		title := strings.TrimSpace(m.input.Value())
		if title != "" {
			m.tasks = append(m.tasks, Task{
				ID:        m.nextID,
				Title:     title,
				Done:      false,
				CreatedAt: time.Now(),
			})
			m.nextID++
			m.cursor = len(m.tasks) - 1
			_ = saveSession(m.tasks)
			m.setNotif(" Task added! ", true)
			m.input.Blur()
			m.state = stateNormal
			m.pane = paneTasks
			return m, doTick()
		}
		m.input.Blur()
		m.state = stateNormal
		m.pane = paneTasks
	case "esc":
		m.input.Blur()
		m.state = stateNormal
	default:
		m.input, cmd = m.input.Update(msg)
	}
	return m, cmd
}

func (m model) updateSettingTimer(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg.String() {
	case "enter":
		raw := strings.TrimSpace(m.input.Value())
		if raw != "" {
			d, err := parseDuration(raw)
			if err != nil || d <= 0 {
				m.setNotif(" Invalid duration. Try: 25m, 5m30s, 1h ", false)
				m.input.Blur()
				m.state = stateNormal
				return m, doTick()
			}
			m.timerDuration = d
			m.timerRemaining = d
			m.timerRunning = false
			m.timerFinished = false
			m.setNotif(fmt.Sprintf(" Timer set to %s ", formatDuration(d)), true)
			m.input.Blur()
			m.state = stateNormal
			return m, doTick()
		}
		m.input.Blur()
		m.state = stateNormal
	case "esc":
		m.input.Blur()
		m.state = stateNormal
	default:
		m.input, cmd = m.input.Update(msg)
	}
	return m, cmd
}

// ---------------------------------------------------------------------------
// View
// ---------------------------------------------------------------------------

func (m model) View() string {
	if m.width == 0 {
		return "Loading…"
	}

	switch m.state {
	case stateSessionPrompt:
		return m.viewSessionPrompt()
	default:
		return m.viewMain()
	}
}

// viewSessionPrompt renders the session carry-over prompt.
func (m model) viewSessionPrompt() string {
	incomplete := incompleteCount(m.prevTasks)
	total := len(m.prevTasks)

	titleLine := promptTitleStyle.Render("  Go Be Productive  ")
	body := promptBodyStyle.Render(fmt.Sprintf(
		"Welcome back! You have %s task%s from your last session\n(%s incomplete, %s done)",
		countStyle.Render(fmt.Sprintf("%d", total)),
		pluralS(total),
		countStyle.Render(fmt.Sprintf("%d", incomplete)),
		countStyle.Render(fmt.Sprintf("%d", total-incomplete)),
	))

	optCarry := "  Carry Over  "
	optFresh := "  Start Fresh  "

	var optA, optB string
	if m.promptSel == 0 {
		optA = promptOptionSelectedStyle.Render(optCarry)
		optB = promptOptionStyle.Render(optFresh)
	} else {
		optA = promptOptionStyle.Render(optCarry)
		optB = promptOptionSelectedStyle.Render(optFresh)
	}

	options := lipgloss.JoinHorizontal(lipgloss.Center, optA, "  ", optB)

	hint := helpDescStyle.Render("← → to select  ·  Enter to confirm  ·  C / S to choose")

	content := lipgloss.JoinVertical(lipgloss.Center,
		titleLine,
		"",
		body,
		"",
		"",
		options,
		"",
		hint,
	)

	box := promptBoxStyle.Render(content)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

// viewMain renders the primary timer + tasks split layout.
func (m model) viewMain() string {
	outerW := m.width
	outerH := m.height

	// Header
	header := m.renderHeader()
	headerH := lipgloss.Height(header)

	// Footer
	footer := m.renderFooter()
	footerH := lipgloss.Height(footer)

	// Notification
	notif := ""
	if m.notification != "" {
		if m.notifSuccess {
			notif = notifSuccessStyle.Width(outerW).Render(m.notification)
		} else {
			notif = notifStyle.Width(outerW).Render(m.notification)
		}
	}
	notifH := 0
	if notif != "" {
		notifH = lipgloss.Height(notif)
	}

	contentH := outerH - headerH - footerH - notifH

	// Split panes ~40/60
	timerW := outerW * 2 / 5
	tasksW := outerW - timerW

	timerPane := m.renderTimerPane(timerW-2, contentH-2)
	tasksPane := m.renderTasksPane(tasksW-2, contentH-2)

	var timerBox, tasksBox string
	if m.pane == paneTimer && m.state == stateNormal {
		timerBox = paneBorderActiveStyle.Width(timerW - 2).Height(contentH - 2).Render(timerPane)
		tasksBox = paneBorderStyle.Width(tasksW - 2).Height(contentH - 2).Render(tasksPane)
	} else {
		timerBox = paneBorderStyle.Width(timerW - 2).Height(contentH - 2).Render(timerPane)
		if m.state == stateAddingTask || m.pane == paneTasks {
			tasksBox = paneBorderActiveStyle.Width(tasksW - 2).Height(contentH - 2).Render(tasksPane)
		} else {
			tasksBox = paneBorderStyle.Width(tasksW - 2).Height(contentH - 2).Render(tasksPane)
		}
	}

	row := lipgloss.JoinHorizontal(lipgloss.Top, timerBox, tasksBox)

	parts := []string{header}
	if notif != "" {
		parts = append(parts, notif)
	}
	parts = append(parts, row, footer)

	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

func (m model) renderHeader() string {
	title := titleStyle.Render("  Go Be Productive")
	sub := subtitleStyle.Render("productivity timer")

	done := 0
	for _, t := range m.tasks {
		if t.Done {
			done++
		}
	}

	stats := ""
	if len(m.tasks) > 0 {
		stats = helpDescStyle.Render(fmt.Sprintf("%d/%d tasks done", done, len(m.tasks)))
	}

	// Build the header without nesting pre-styled strings inside another Render call.
	// Pad the middle gap with plain spaces so no ANSI codes are nested inside a background render.
	left := title + "  " + sub
	leftW := lipgloss.Width(left)
	statsW := lipgloss.Width(stats)
	gap := m.width - leftW - statsW
	if gap < 1 {
		gap = 1
	}
	line := lipgloss.NewStyle().Background(colorMantle).Render(left) +
		lipgloss.NewStyle().Width(gap).Background(colorMantle).Render("") +
		lipgloss.NewStyle().Background(colorMantle).Render(stats)
	return line
}

func (m model) renderFooter() string {
	type binding struct{ key, desc string }

	var keys []binding
	switch m.state {
	case stateAddingTask:
		keys = []binding{{"Enter", "add"}, {"Esc", "cancel"}}
	case stateSettingTimer:
		keys = []binding{{"Enter", "set"}, {"Esc", "cancel"}}
	default:
		if m.pane == paneTimer {
			soundDesc := "mute"
			if !m.soundEnabled {
				soundDesc = "unmute"
			}
			keys = []binding{
				{"Space", "start/pause"},
				{"r", "reset"},
				{"t", "set duration"},
				{"m", soundDesc},
				{"Tab", "switch pane"},
				{"q", "quit"},
			}
		} else {
			keys = []binding{
				{"↑↓", "navigate"},
				{"Space", "toggle done"},
				{"a", "add task"},
				{"d", "delete"},
				{"D", "clear done"},
				{"Tab", "switch pane"},
				{"q", "quit"},
			}
		}
	}

	var parts []string
	for i, k := range keys {
		part := helpKeyStyle.Render(k.key) + " " + helpDescStyle.Render(k.desc)
		parts = append(parts, part)
		if i < len(keys)-1 {
			parts = append(parts, "  "+helpSepStyle.String()+"  ")
		}
	}

	line := lipgloss.NewStyle().
		Width(m.width).
		Background(colorMantle).
		Padding(0, 1).
		Render(strings.Join(parts, ""))

	return line
}

// renderTimerPane renders the timer section content.
func (m model) renderTimerPane(w, h int) string {
	var lines []string

	// Pane title
	label := "TIMER"
	if m.pane == paneTimer && m.state == stateNormal {
		lines = append(lines, paneTitleActiveStyle.Render(label))
	} else {
		lines = append(lines, paneTitleStyle.Render(label))
	}
	lines = append(lines, "")

	// Big time display
	timeStr := formatDuration(m.timerRemaining)
	var timeDisplay string
	switch {
	case m.timerFinished:
		timeDisplay = timerFinishedStyle.Render(bigTime(timeStr))
	case m.timerRunning:
		timeDisplay = timerRunningStyle.Render(bigTime(timeStr))
	case m.timerRemaining < m.timerDuration:
		timeDisplay = timerPausedStyle.Render(bigTime(timeStr))
	default:
		timeDisplay = timerDisplayStyle.Render(bigTime(timeStr))
	}

	lines = append(lines, lipgloss.NewStyle().Width(w).Align(lipgloss.Center).Render(timeDisplay))
	lines = append(lines, "")

	// Progress bar
	progressW := w - 4
	if progressW < 4 {
		progressW = 4
	}
	var ratio float64
	if m.timerDuration > 0 {
		ratio = 1.0 - float64(m.timerRemaining)/float64(m.timerDuration)
	}
	bar := renderProgressBar(progressW, ratio)
	pct := fmt.Sprintf(" %.0f%%", ratio*100)
	lines = append(lines, lipgloss.NewStyle().Width(w).Align(lipgloss.Center).Render(bar+helpDescStyle.Render(pct)))
	lines = append(lines, "")

	// Status text
	var status string
	switch {
	case m.timerFinished:
		status = statusFinishedStyle.Render("✓ Complete! Press Space to reset")
	case m.timerRunning:
		status = statusRunningStyle.Render("● Running")
	case m.timerRemaining < m.timerDuration && !m.timerRunning:
		status = statusPausedStyle.Render("⏸ Paused")
	default:
		status = statusIdleStyle.Render("○ Ready")
	}
	lines = append(lines, lipgloss.NewStyle().Width(w).Align(lipgloss.Center).Render(status))
	lines = append(lines, "")

	// Set timer input (if active)
	if m.state == stateSettingTimer {
		lines = append(lines, "")
		lines = append(lines, inputLabelStyle.Render(" Set duration:"))
		lines = append(lines, " "+m.input.View())
		lines = append(lines, inputHintStyle.Render("  e.g. 25m  5m30s  1h  90s"))
	} else {
		// Duration hint + sound toggle indicator
		soundIcon := lipgloss.NewStyle().Foreground(colorGreen).Render("♪")
		if !m.soundEnabled {
			soundIcon = lipgloss.NewStyle().Foreground(colorMuted).Render("✕")
		}
		durationLine := helpDescStyle.Render("Duration: "+formatDuration(m.timerDuration)) + "  " + soundIcon
		lines = append(lines, "")
		lines = append(lines, centerString(durationLine, w))

		// Dog
		lines = append(lines, "")
		for _, dogLine := range dogLines(m) {
			lines = append(lines, centerString(dogLine, w))
		}
	}

	return strings.Join(lines, "\n")
}

// renderTasksPane renders the task list content.
func (m model) renderTasksPane(w, h int) string {
	var lines []string

	done := 0
	for _, t := range m.tasks {
		if t.Done {
			done++
		}
	}

	countBadge := countStyle.Render(fmt.Sprintf("  %d/%d", done, len(m.tasks)))
	if m.pane == paneTasks && (m.state == stateNormal || m.state == stateAddingTask) {
		lines = append(lines, paneTitleActiveStyle.Render("TASKS")+countBadge)
	} else {
		lines = append(lines, paneTitleStyle.Render("TASKS")+countBadge)
	}
	lines = append(lines, "")

	if len(m.tasks) == 0 && m.state != stateAddingTask {
		empty := lipgloss.NewStyle().
			Width(w).
			Align(lipgloss.Center).
			Foreground(colorMuted).
			Italic(true).
			Render("No tasks yet\nPress 'a' to add one")
		lines = append(lines, "", empty)
	}

	// Task list - how many rows we can show
	maxVisible := h - 4
	if m.state == stateAddingTask {
		maxVisible -= 4
	}
	if maxVisible < 1 {
		maxVisible = 1
	}

	start := 0
	if m.cursor >= maxVisible {
		start = m.cursor - maxVisible + 1
	}
	end := start + maxVisible
	if end > len(m.tasks) {
		end = len(m.tasks)
	}

	for i := start; i < end; i++ {
		t := m.tasks[i]
		selected := i == m.cursor && (m.pane == paneTasks && m.state == stateNormal)

		var check, text string
		if t.Done {
			check = checkboxDone
			if selected {
				text = taskSelectedDoneStyle.Width(w - 4).Render(t.Title)
			} else {
				text = taskDoneStyle.Width(w - 4).Render(t.Title)
			}
		} else {
			check = checkboxTodo
			if selected {
				text = taskSelectedStyle.Width(w - 4).Render(t.Title)
			} else {
				text = taskPendingStyle.Width(w - 4).Render(t.Title)
			}
		}

		prefix := "  "
		if selected {
			prefix = lipgloss.NewStyle().Foreground(colorPrimary).Render("▸ ")
		}

		lines = append(lines, prefix+check+" "+text)
	}

	// Scroll indicator
	if len(m.tasks) > maxVisible {
		shown := fmt.Sprintf("%d-%d of %d", start+1, end, len(m.tasks))
		lines = append(lines, helpDescStyle.Render("  "+shown))
	}

	// Add task input
	if m.state == stateAddingTask {
		lines = append(lines, "")
		lines = append(lines, inputLabelStyle.Render(" New task:"))
		lines = append(lines, " "+m.input.View())
		lines = append(lines, inputHintStyle.Render("  Enter to add  ·  Esc to cancel"))
	}

	return strings.Join(lines, "\n")
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func (m *model) setNotif(msg string, success bool) {
	m.notification = msg
	m.notifSuccess = success
	m.notifTicks = 3
}

func renderProgressBar(width int, ratio float64) string {
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	filled := int(float64(width) * ratio)
	empty := width - filled
	bar := progressFilledStyle.Render(strings.Repeat("█", filled)) +
		progressEmptyStyle.Render(strings.Repeat("░", empty))
	return bar
}

// bigTime renders the time string in a large ASCII-art-like style using
// double-width unicode block characters for visual impact.
func bigTime(s string) string {
	// Use a simple large font via padding and bold — keeps it clean.
	return lipgloss.NewStyle().
		Bold(true).
		Padding(1, 2).
		Render(s)
}

func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	if h > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}

// parseDuration extends time.ParseDuration to support plain minutes like "25m".
func parseDuration(s string) (time.Duration, error) {
	return time.ParseDuration(s)
}

func pluralS(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// dogLines returns a proper ASCII dog that reacts to the timer state.
// Every line is exactly 11 visible characters wide so they all receive the
// same left-padding from centerString and stay aligned.
//
//	idle / sleeping:        running:            finished:
//	  /\   /\              /\   /\              /\   /\
//	 /  \_/  \            /  \_/  \            /  \_/  \
//	|  -   -  |          |  °   °  |          |  ^   ^  |
//	|    ω    |          |    ω    |          |    ω    |
//	 \_______/            \_______/            \_______/
//	   |   |                |   |             /|   |\
//	  (_) (_)              (_) (_)            \(_) (_)/
//	   z  z  z                                  woof!
func dogLines(m model) []string {
	body   := lipgloss.NewStyle().Foreground(colorPeach)
	eyes   := lipgloss.NewStyle().Foreground(colorYellow).Bold(true)
	nose   := lipgloss.NewStyle().Foreground(colorPrimary)
	speech := lipgloss.NewStyle().Foreground(colorYellow).Bold(true)
	zzz    := lipgloss.NewStyle().Foreground(colorMuted)

	// Shared structural lines (all exactly 11 visible chars).
	ears  := body.Render(`  /\   /\  `)
	head  := body.Render(` /  \_/  \ `)
	snout := body.Render(`|    `) + nose.Render(`ω`) + body.Render(`    |`)
	belly := body.Render(` \_______/ `)
	legs  := body.Render(`   |   |   `)
	paws  := body.Render(`  (_) (_)  `)

	eyeLine := func(c string) string {
		return body.Render(`|  `) + eyes.Render(c) + body.Render(`   `) + eyes.Render(c) + body.Render(`  |`)
	}

	switch {
	case m.timerFinished:
		return []string{
			ears,
			head,
			eyeLine(`^`),
			snout,
			belly,
			body.Render(`  /|   |\  `), // arms raised
			body.Render(`  \(_) (_)/`), // paws up
			speech.Render(`   woof!   `),
		}
	case m.timerRunning:
		return []string{
			ears,
			head,
			eyeLine(`°`),
			snout,
			belly,
			legs,
			paws,
		}
	default: // idle / paused
		return []string{
			ears,
			head,
			eyeLine(`-`),
			snout,
			belly,
			legs,
			paws,
			zzz.Render(`   z  z  z `),
		}
	}
}

// centerString prepends spaces to s so it sits centred in a field of the given
// visual width. Manual padding avoids nesting pre-coloured strings inside
// another lipgloss Render call.
func centerString(s string, width int) string {
	sw := lipgloss.Width(s)
	pad := (width - sw) / 2
	if pad < 0 {
		pad = 0
	}
	return strings.Repeat(" ", pad) + s
}

// ---------------------------------------------------------------------------
// Main
// ---------------------------------------------------------------------------

func main() {
	p := tea.NewProgram(
		initialModel(),
		tea.WithAltScreen(),
	)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
