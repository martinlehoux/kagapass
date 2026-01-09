package status

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Code int

const (
	None Code = iota
	SuccessCode
	ErrorCode
)

type Status struct {
	code    Code
	message string
}

// ClearStatusMsg is sent when a status should be cleared
type ClearStatusMsg struct{}

// DefaultClearDuration is the default time after which status messages auto-clear
const DefaultClearDuration = 3 * time.Second

func Success(message string) Status {
	return Status{code: SuccessCode, message: message}
}

func Error(message string) Status {
	return Status{code: ErrorCode, message: message}
}

func (status Status) Render() string {
	switch status.code {
	case SuccessCode:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#32D74B")).Render(status.message)
	case ErrorCode:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#FF0000")).Render(status.message)
	case None:
		return ""
	default:
		panic("unknown status code")
	}
}

// ClearAfter returns a command that clears the status after a duration
func ClearAfter(duration time.Duration) tea.Cmd {
	return tea.Tick(duration, func(time.Time) tea.Msg {
		return ClearStatusMsg{}
	})
}

// Set updates the status and returns a command to auto-clear it
// This is a convenience function that combines setting status and scheduling clear
func Set(s *Status, newStatus Status) tea.Cmd {
	*s = newStatus
	if newStatus.code != None {
		return ClearAfter(DefaultClearDuration)
	}
	return nil
}
