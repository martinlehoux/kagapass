package models

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/martinlehoux/kagapass/internal/clipboard"
	"github.com/martinlehoux/kagapass/internal/types"
	"github.com/martinlehoux/kagapass/internal/ui/status"
	"github.com/martinlehoux/kagapass/internal/ui/style"
)

// DetailsModel handles the entry details screen.
type DetailsModel struct {
	entry        types.Entry
	scroll       int
	clipboard    *clipboard.Clipboard
	status       status.Status
	showPassword bool
}

// NewDetailsModel creates a new details model.
func NewDetailsModel(clipboard *clipboard.Clipboard, entry types.Entry) *DetailsModel {
	return &DetailsModel{
		entry:        entry,
		scroll:       0,
		clipboard:    clipboard,
		status:       status.Status{},
		showPassword: false,
	}
}

// Update implements tea.Model.
func (m *DetailsModel) Update(msg tea.Msg) (*DetailsModel, tea.Cmd) {
	switch msg := msg.(type) {
	case status.ClearStatusMsg:
		m.status = status.Status{}
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.scroll > 0 {
				m.scroll--
			}
		case "down", "j":
			// TODO: Implement proper scrolling based on content height
			m.scroll++
		case "ctrl+b":
			if m.clipboard != nil && m.entry.Username != "" {
				err := m.clipboard.Copy(m.entry.Username, 30*time.Second)
				if err != nil {
					return m, status.Set(&m.status, status.Error("Failed to copy username"))
				} else {
					return m, status.Set(&m.status, status.Success("Username copied to clipboard (will clear in 30s)"))
				}
			} else {
				return m, status.Set(&m.status, status.Error("No username to copy"))
			}
		case "ctrl+c":
			if m.clipboard != nil && m.entry.Password != "" {
				err := m.clipboard.Copy(m.entry.Password, 30*time.Second)
				if err != nil {
					return m, status.Set(&m.status, status.Error("Failed to copy password"))
				} else {
					return m, status.Set(&m.status, status.Success("Password copied to clipboard (will clear in 30s)"))
				}
			} else {
				return m, status.Set(&m.status, status.Error("No password to copy"))
			}
		case "ctrl+p":
			m.showPassword = !m.showPassword
			if m.showPassword {
				return m, status.Set(&m.status, status.Success("Password revealed"))
			} else {
				return m, status.Set(&m.status, status.Success("Password hidden"))
			}
		}
	}

	return m, nil
}

// View implements tea.Model.
func (m *DetailsModel) View() string {
	var b strings.Builder

	b.WriteString(style.ViewTitle.Render("Entry Details") + "\n\n")

	b.WriteString(m.status.Render() + "\n\n")

	// Entry details
	b.WriteString(fmt.Sprintf("Title:    %s\n", m.entry.Title))
	b.WriteString(fmt.Sprintf("Username: %s\n", m.entry.Username))

	// Show password based on visibility toggle
	var passwordDisplay string
	if m.showPassword {
		passwordDisplay = m.entry.Password
	} else {
		passwordDisplay = strings.Repeat("*", 12)
	}

	b.WriteString(fmt.Sprintf("Password: %s\n", passwordDisplay))

	if m.entry.URL != "" {
		b.WriteString(fmt.Sprintf("URL:      %s\n", m.entry.URL))
	}

	if m.entry.Group != "" {
		b.WriteString(fmt.Sprintf("Group:    %s\n", m.entry.Group))
	}

	b.WriteString("\n")

	// Notes section
	if m.entry.Notes != "" {
		b.WriteString("Notes:\n")
		// TODO: Handle scrolling for long notes
		noteLines := strings.Split(m.entry.Notes, "\n")
		for _, line := range noteLines {
			b.WriteString(line + "\n")
		}

		b.WriteString("\n")
	}

	// Custom fields section
	if len(m.entry.CustomFields) > 0 {
		b.WriteString("Custom Fields:\n")
		for key, value := range m.entry.CustomFields {
			b.WriteString(fmt.Sprintf("  %s: %s\n", key, value))
		}

		b.WriteString("\n")
	}

	// Timestamps
	if !m.entry.Modified.IsZero() {
		b.WriteString(fmt.Sprintf("Modified: %s\n", m.entry.Modified.Format("2006-01-02 15:04:05")))
	}

	if !m.entry.Created.IsZero() {
		b.WriteString(fmt.Sprintf("Created:  %s\n", m.entry.Created.Format("2006-01-02 15:04:05")))
	}

	b.WriteString("\n")

	// Footer
	footer := "[^B] User  [^C] Pass  [^G] Gen  [^P] Show  [Esc] Back"
	b.WriteString(lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262")).
		Render(footer))

	return b.String()
}
