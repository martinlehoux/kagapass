package models

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/martinlehoux/kagapass/internal/types"
	"github.com/martinlehoux/kagapass/internal/ui/status"
	"github.com/martinlehoux/kagapass/internal/ui/style"
)

// FileSelectModel handles the file selection screen.
type FileSelectModel struct {
	// Commands
	unlockDatabase *UnlockDatabase

	databases     types.DatabaseList
	cursor        int
	databaseInput textinput.Model
	status        status.Status
}

func NewFileSelectModel(databases types.DatabaseList, unlockDatabase *UnlockDatabase) *FileSelectModel {
	return &FileSelectModel{
		unlockDatabase: unlockDatabase,
		databases:      databases,
		databaseInput:  textinput.New(),
		cursor:         0,
		status:         status.Status{},
	}
}

func (m *FileSelectModel) Init() tea.Cmd {
	return textinput.Blink
}

// Update implements tea.Model.
func (m *FileSelectModel) Update(msg tea.Msg) (*FileSelectModel, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case status.ClearStatusMsg:
		m.status = status.Status{}
		return m, nil
	case tea.KeyMsg:
		// Handle input mode first - takes priority over navigation
		if m.databaseInput.Focused() {
			switch msg.String() {
			case "esc":
				m.databaseInput.Blur()
				m.databaseInput.Reset()
				m.status = status.Status{}
			case "enter":
				return m.addDatabase()
			default:
				m.databaseInput, cmd = m.databaseInput.Update(msg)

				return m, cmd
			}
		} else {
			// Handle navigation mode
			switch msg.String() {
			case "up", "k":
				if m.cursor > 0 {
					m.cursor--
				}
			case "down", "j":
				if m.cursor < len(m.databases.Databases)-1 {
					m.cursor++
				}
			case "a":
				m.databaseInput.Focus()
				m.status = status.Status{}
			case "d":
				m, cmd = m.removeDatabase()

				return m, cmd
			case "enter":
				if len(m.databases.Databases) > 0 && m.cursor < len(m.databases.Databases) {
					return m, m.unlockDatabase.Handle(m.databases.Databases[m.cursor], []byte{})
				}
			case "esc":
				return m, tea.Quit
			}
		}
	}

	return m, nil
}

// View implements tea.Model.
func (m *FileSelectModel) View() string {
	var b strings.Builder

	title := style.ViewTitle.Render("KagaPass - Select Database")
	b.WriteString(title + "\n\n")

	b.WriteString(m.status.Render() + "\n\n")

	if m.databaseInput.Focused() {
		b.WriteString("Enter path to KeePass database (.kdbx file):\n\n")
		b.WriteString(m.databaseInput.View() + "\n\n")
		b.WriteString("[Enter] Add  [Esc] Cancel\n")

		return b.String()
	}

	if len(m.databases.Databases) == 0 {
		b.WriteString("No KeePass databases configured.\n\n")
		b.WriteString("Press 'a' to add a database file, 'Esc' to quit.\n")

		return b.String()
	}

	b.WriteString("Select KeePass Database:\n\n")

	// Database list
	for i, db := range m.databases.Databases {
		cursor := " "
		if m.cursor == i {
			cursor = "▶"
		}

		name := db.Name
		if name == "" {
			name = fmt.Sprintf("Database %d", i+1)
		}

		line := fmt.Sprintf("  %s %s", cursor, name)

		if len(db.Path) > 0 {
			maxPathLen := 40

			path := db.Path

			if len(path) > maxPathLen {
				path = "..." + path[len(path)-maxPathLen+3:]
			}

			line += fmt.Sprintf("  (%s)", path)
		}

		if m.cursor == i {
			line = lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4")).Render(line)
		}

		b.WriteString(line + "\n")
	}

	b.WriteString("\n")

	// Footer
	footer := "[Enter] Open  [Esc] Quit  [a] Add new file  [d] Remove"
	b.WriteString(lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262")).
		Render(footer))

	return b.String()
}

// addDatabase validates and adds a new database to the list.
func (m *FileSelectModel) addDatabase() (*FileSelectModel, tea.Cmd) {
	path := strings.TrimSpace(m.databaseInput.Value())

	// Validate path
	if path == "" {
		return m, status.Set(&m.status, status.Error("Path cannot be empty"))
	}

	// Check if already in list
	for _, db := range m.databases.Databases {
		if db.Path == path {
			return m, status.Set(&m.status, status.Error("Database already in list"))
		}
	}

	// Add database
	newDB := types.Database{
		Name:         filepath.Base(path),
		Path:         path,
		LastAccessed: time.Now(),
	}

	m.databases.Databases = append(m.databases.Databases, newDB)
	m.cursor = len(m.databases.Databases) - 1
	m.databaseInput.Blur()
	m.databaseInput.Reset()

	return m, tea.Batch(
		func() tea.Msg {
			return UpdateDatabaseListMsg{DatabaseList: m.databases}
		},
		status.Set(&m.status, status.Success("Added database: "+newDB.Name)),
	)
}

func (m *FileSelectModel) removeDatabase() (*FileSelectModel, tea.Cmd) {
	if m.cursor < 0 || m.cursor >= len(m.databases.Databases) {
		return m, nil
	}

	deleted := m.databases.Databases[m.cursor]
	m.databases.Databases = append(m.databases.Databases[:m.cursor], m.databases.Databases[m.cursor+1:]...)
	m.cursor = max(0, m.cursor-1)

	return m, tea.Batch(
		func() tea.Msg {
			return UpdateDatabaseListMsg{DatabaseList: m.databases}
		},
		status.Set(&m.status, status.Success("Removed database: "+deleted.Name)),
	)
}

// UpdateDatabaseListMsg is sent when the database list is modified.
type UpdateDatabaseListMsg struct {
	DatabaseList types.DatabaseList
}
