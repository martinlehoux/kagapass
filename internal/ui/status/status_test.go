package status

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAutoClearStatus(t *testing.T) {
	var s Status

	// Test that Set returns a clear command for success status
	cmd := Set(&s, Success("Test success message"))
	require.NotNil(t, cmd, "Set should return a command for success status")
	assert.Equal(t, SuccessCode, s.code)
	assert.Equal(t, "Test success message", s.message)

	// Execute the command and verify it returns ClearStatusMsg after delay
	msg := cmd()
	_, ok := msg.(ClearStatusMsg)
	assert.True(t, ok, "Command should return ClearStatusMsg")

	// Test that Set returns a clear command for error status
	cmd = Set(&s, Error("Test error message"))
	require.NotNil(t, cmd, "Set should return a command for error status")
	assert.Equal(t, ErrorCode, s.code)
	assert.Equal(t, "Test error message", s.message)

	// Execute the command and verify it returns ClearStatusMsg
	msg = cmd()
	_, ok = msg.(ClearStatusMsg)
	assert.True(t, ok, "Command should return ClearStatusMsg")

	// Test that Set returns nil for None status
	cmd = Set(&s, Status{code: None, message: ""})
	assert.Nil(t, cmd, "Set should return nil for None status")
	assert.Equal(t, None, s.code)
}

func TestClearAfterDuration(t *testing.T) {
	// Test with custom duration
	duration := 10 * time.Millisecond
	cmd := ClearAfter(duration)
	require.NotNil(t, cmd)

	// Execute command - it should use tea.Tick which returns the message after duration
	start := time.Now()
	msg := cmd()
	elapsed := time.Since(start)

	_, ok := msg.(ClearStatusMsg)
	assert.True(t, ok, "Should return ClearStatusMsg")

	// Verify timing is approximately correct (with some tolerance for test execution)
	assert.GreaterOrEqual(t, elapsed, duration, "Should wait at least the specified duration")
	assert.Less(t, elapsed, duration+50*time.Millisecond, "Should not wait much longer than specified")
}

func TestStatusRender(t *testing.T) {
	// Test success rendering
	s := Success("Success message")
	rendered := s.Render()
	assert.Contains(t, rendered, "Success message")
	assert.NotEmpty(t, rendered)

	// Test error rendering
	s = Error("Error message")
	rendered = s.Render()
	assert.Contains(t, rendered, "Error message")
	assert.NotEmpty(t, rendered)

	// Test none rendering
	s = Status{code: None}
	rendered = s.Render()
	assert.Empty(t, rendered)
}

func TestDefaultClearDuration(t *testing.T) {
	// Verify the default duration is reasonable
	assert.Equal(t, 3*time.Second, DefaultClearDuration)
}

func TestIntegrationStatusLifecycle(t *testing.T) {
	// Simulate a complete status lifecycle
	var s Status

	// 1. Set a status message
	cmd := Set(&s, Success("Operation completed"))
	assert.Equal(t, SuccessCode, s.code)
	assert.NotNil(t, cmd)

	// 2. Render the status
	rendered := s.Render()
	assert.Contains(t, rendered, "Operation completed")

	// 3. Clear the status (simulating receiving ClearStatusMsg)
	s = Status{code: None}
	assert.Equal(t, None, s.code)
	assert.Empty(t, s.Render())
}

// TestStatusInModel simulates how status would be used in a Bubble Tea model
func TestStatusInModel(t *testing.T) {
	type MockModel struct {
		status Status
	}

	m := MockModel{}

	// Simulate setting status and getting clear command
	cmd := Set(&m.status, Error("Something went wrong"))
	require.NotNil(t, cmd)
	assert.Equal(t, ErrorCode, m.status.code)

	// Simulate receiving ClearStatusMsg in Update
	msg := cmd()
	if _, ok := msg.(ClearStatusMsg); ok {
		m.status = Status{code: None}
	}

	assert.Equal(t, None, m.status.code)
	assert.Empty(t, m.status.Render())
}

func TestBatchWithStatusSet(t *testing.T) {
	// Test that status.Set can be used with tea.Batch
	var s Status

	cmd1 := func() tea.Msg { return "other message" }
	cmd2 := Set(&s, Success("Batched status"))

	batchCmd := tea.Batch(cmd1, cmd2)
	require.NotNil(t, batchCmd)

	// The status should be set
	assert.Equal(t, SuccessCode, s.code)
	assert.Equal(t, "Batched status", s.message)
}
