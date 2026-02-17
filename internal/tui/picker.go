package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/daviskregers/reviewinator/internal/config"
)

// Result holds the output from the TUI picker.
type Result struct {
	Directory          string
	IncludeDescription bool
	IncludeDiffHunks   bool
	Cancelled          bool
}

// focusArea tracks which part of the UI is focused.
type focusArea int

const (
	focusList focusArea = iota
	focusOptions
	focusTextInput
)

// dirItem implements list.Item for directory entries.
type dirItem struct {
	path      string
	isNewItem bool
}

func (d dirItem) Title() string {
	if d.isNewItem {
		return "+ Create new directory..."
	}
	return d.path
}

func (d dirItem) Description() string { return "" }
func (d dirItem) FilterValue() string {
	if d.isNewItem {
		return "create new directory"
	}
	return d.path
}

// model is the bubbletea model for the directory picker.
type model struct {
	list      list.Model
	textInput textinput.Model
	focus     focusArea
	result    Result
	options   [2]bool // [0] = include diff hunks, [1] = include description
	optCursor int     // which option is highlighted (0 or 1)
	width     int
	height    int
	quitting  bool
}

var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	optionStyle   = lipgloss.NewStyle().PaddingLeft(2)
	selectedStyle = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("205"))
	helpStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("241")).PaddingTop(1)
	sectionStyle  = lipgloss.NewStyle().PaddingTop(1).PaddingLeft(1)
)

func newModel(cfg *config.Config) model {
	// Build list items from recent directories.
	items := make([]list.Item, 0, len(cfg.RecentDirectories)+1)
	for _, dir := range cfg.RecentDirectories {
		items = append(items, dirItem{path: dir})
	}
	items = append(items, dirItem{isNewItem: true})

	// Create delegate with compact styling (no description).
	delegate := list.NewDefaultDelegate()
	delegate.ShowDescription = false
	delegate.SetHeight(1)

	l := list.New(items, delegate, 0, 0)
	l.Title = "Select output directory"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	l.SetShowHelp(false)
	l.DisableQuitKeybindings()

	// Text input for new directory path.
	ti := textinput.New()
	ti.Placeholder = "Enter directory path (~ supported)"
	ti.CharLimit = 256
	ti.Width = 60

	startFocus := focusList
	if len(cfg.RecentDirectories) == 0 {
		startFocus = focusTextInput
		ti.Focus()
	}

	return model{
		list:      l,
		textInput: ti,
		focus:     startFocus,
		options:   [2]bool{cfg.Options.IncludeDiffHunks, cfg.Options.IncludeDescription},
		optCursor: 0,
	}
}

func (m model) Init() tea.Cmd {
	if m.focus == focusTextInput {
		return textinput.Blink
	}
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		// Reserve space for options and help.
		listHeight := m.height - 10
		if listHeight < 5 {
			listHeight = 5
		}
		m.list.SetSize(m.width-4, listHeight)
		return m, nil

	case tea.KeyMsg:
		// Global quit.
		if key.Matches(msg, key.NewBinding(key.WithKeys("ctrl+c"))) {
			m.result.Cancelled = true
			m.quitting = true
			return m, tea.Quit
		}

		switch m.focus {
		case focusList:
			return m.updateList(msg)
		case focusOptions:
			return m.updateOptions(msg)
		case focusTextInput:
			return m.updateTextInput(msg)
		}
	}

	// Pass through other messages to list.
	if m.focus == focusList {
		var cmd tea.Cmd
		m.list, cmd = m.list.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Don't intercept keys when the list is filtering.
	if m.list.FilterState() == list.Filtering {
		var cmd tea.Cmd
		m.list, cmd = m.list.Update(msg)
		return m, cmd
	}

	switch msg.String() {
	case "enter":
		if item, ok := m.list.SelectedItem().(dirItem); ok {
			if item.isNewItem {
				m.focus = focusTextInput
				m.textInput.Focus()
				return m, textinput.Blink
			}
			m.result.Directory = item.path
			m.result.IncludeDiffHunks = m.options[0]
			m.result.IncludeDescription = m.options[1]
			m.quitting = true
			return m, tea.Quit
		}

	case "tab":
		m.focus = focusOptions
		return m, nil

	case "esc":
		// If we're in filter results, let the list handle it (clears filter).
		if m.list.FilterState() == list.FilterApplied {
			var cmd tea.Cmd
			m.list, cmd = m.list.Update(msg)
			return m, cmd
		}
		m.result.Cancelled = true
		m.quitting = true
		return m, tea.Quit
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) updateOptions(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "j", "down":
		m.optCursor = (m.optCursor + 1) % 2
	case "k", "up":
		m.optCursor = (m.optCursor + 1) % 2
	case " ", "enter":
		m.options[m.optCursor] = !m.options[m.optCursor]
	case "tab":
		m.focus = focusList
	case "esc":
		m.result.Cancelled = true
		m.quitting = true
		return m, tea.Quit
	}
	return m, nil
}

func (m model) updateTextInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		dir := expandPath(m.textInput.Value())
		if strings.TrimSpace(dir) == "" {
			return m, nil
		}
		m.result.Directory = dir
		m.result.IncludeDiffHunks = m.options[0]
		m.result.IncludeDescription = m.options[1]
		m.quitting = true
		return m, tea.Quit

	case "esc":
		m.focus = focusList
		m.textInput.Blur()
		return m, nil
	}

	var cmd tea.Cmd
	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m model) View() string {
	if m.quitting {
		return ""
	}

	var b strings.Builder

	switch m.focus {
	case focusList:
		b.WriteString(m.list.View())
	case focusTextInput:
		b.WriteString(titleStyle.Render("Enter new directory path:"))
		b.WriteString("\n\n")
		b.WriteString("  " + m.textInput.View())
		b.WriteString("\n")
	case focusOptions:
		b.WriteString(m.list.View())
	}

	// Options section.
	b.WriteString("\n")
	b.WriteString(sectionStyle.Render("Options:"))
	b.WriteString("\n")

	optLabels := [2]string{"Include diff hunks", "Include PR description"}
	for i, label := range optLabels {
		check := "[ ]"
		if m.options[i] {
			check = "[x]"
		}

		line := fmt.Sprintf("%s %s", check, label)
		if m.focus == focusOptions && m.optCursor == i {
			b.WriteString(selectedStyle.Render("> " + line))
		} else {
			b.WriteString(optionStyle.Render("  " + line))
		}
		b.WriteString("\n")
	}

	// Help line.
	var helpText string
	switch m.focus {
	case focusList:
		helpText = "↑↓/jk: navigate  /: filter  tab: options  enter: select  esc: cancel"
	case focusOptions:
		helpText = "↑↓/jk: navigate  space/enter: toggle  tab: back to list  esc: cancel"
	case focusTextInput:
		helpText = "enter: confirm  esc: back"
	}
	b.WriteString(helpStyle.Render(helpText))

	return b.String()
}

// expandPath expands ~ to the user's home directory.
func expandPath(path string) string {
	if strings.HasPrefix(path, "~/") || path == "~" {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return filepath.Join(home, path[1:])
	}
	return path
}

// Run launches the TUI picker and returns the user's selection.
func Run(cfg *config.Config) (Result, error) {
	m := newModel(cfg)
	p := tea.NewProgram(m, tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		return Result{Cancelled: true}, err
	}

	result := finalModel.(model).result
	return result, nil
}
