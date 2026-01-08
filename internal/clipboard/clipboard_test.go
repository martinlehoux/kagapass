package clipboard

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCopyWithoutClearTime(t *testing.T) {
	manager := New()

	// Test copying without auto-clear (0 duration)
	err := manager.Copy("test content", 0)
	if err != nil {
		t.Skipf("Clipboard not available in test environment: %v", err)
	}

	// Should not have a timer set
	assert.Nil(t, manager.clearTimer)
}

func TestCopyWithClearTime(t *testing.T) {
	manager := New()
	testContent := "test content for auto-clear"

	// Test copying with auto-clear
	err := manager.Copy(testContent, 100*time.Millisecond)
	if err != nil {
		t.Skipf("Clipboard not available in test environment: %v", err)
	}

	// Should have a timer set
	assert.NotNil(t, manager.clearTimer)

	// Verify content is there initially
	initial, err := manager.Get()
	if err != nil {
		t.Skipf("Can't read clipboard to verify test: %v", err)
	}

	assert.Equal(t, testContent, initial)

	// Wait for timer to complete
	time.Sleep(150 * time.Millisecond)

	// Verify clipboard was actually cleared
	after, err := manager.Get()
	if assert.NoError(t, err) {
		assert.NotEqual(t, testContent, after)
	}
}

func TestCopyOverwrite(t *testing.T) {
	manager := New()

	// First copy with timer
	err := manager.Copy("first content", 500*time.Millisecond)
	if err != nil {
		t.Skipf("Clipboard not available in test environment: %v", err)
	}

	assert.NotNil(t, manager.clearTimer)

	// Second copy should cancel first timer and create a new one
	err = manager.Copy("second content", 500*time.Millisecond)
	if err != nil {
		t.Skipf("Clipboard not available in test environment: %v", err)
	}

	// Should still have a timer (even if it's a new one)
	assert.NotNil(t, manager.clearTimer)
}

func TestClear(t *testing.T) {
	manager := New()

	// Set up a timer first
	err := manager.Copy("content to clear", 500*time.Millisecond)
	if err != nil {
		t.Skipf("Clipboard not available in test environment: %v", err)
	}

	assert.NotNil(t, manager.clearTimer)

	// Clear should stop the timer
	err = manager.Clear()
	assert.NoError(t, err)

	assert.Nil(t, manager.clearTimer)
}

func TestStopAutoClearing(t *testing.T) {
	manager := New()

	// Set up a timer
	err := manager.Copy("content", 500*time.Millisecond)
	if err != nil {
		t.Skipf("Clipboard not available in test environment: %v", err)
	}

	assert.NotNil(t, manager.clearTimer)

	manager.StopAutoClearing()

	assert.Nil(t, manager.clearTimer)
}

func TestStopAutoClearingWithoutTimer(t *testing.T) {
	manager := New()

	// Should not panic when no timer is set
	manager.StopAutoClearing()

	assert.Nil(t, manager.clearTimer)
}

func TestCopyEmptyString(t *testing.T) {
	manager := New()

	err := manager.Copy("", 100*time.Millisecond)
	if err != nil {
		t.Skipf("Clipboard not available in test environment: %v", err)
	}

	// Should still set up timer even for empty string
	assert.NotNil(t, manager.clearTimer)
}

func TestMultipleCopiesRapidly(t *testing.T) {
	manager := New()

	// Copy multiple times rapidly
	for i := 0; i < 5; i++ {
		err := manager.Copy("content "+string(rune('A'+i)), 200*time.Millisecond)
		if err != nil {
			t.Skipf("Clipboard not available in test environment: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Should have only one timer at the end
	assert.NotNil(t, manager.clearTimer)
}

func TestCopyAndGet(t *testing.T) {
	manager := New()

	testContent := "test clipboard content"

	// Copy content
	err := manager.Copy(testContent, 0)
	if err != nil {
		t.Skipf("Clipboard not available in test environment: %v", err)
	}

	// Get content back
	retrieved, err := manager.Get()
	assert.NoError(t, err)

	assert.Equal(t, testContent, retrieved)
}
