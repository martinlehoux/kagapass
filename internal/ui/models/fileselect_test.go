package models

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/martinlehoux/kagapass/internal/testor"
	"github.com/martinlehoux/kagapass/internal/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInputModeNavigationKeyConflicts(t *testing.T) {
	model := NewFileSelectModel(types.DatabaseList{}, unlockDatabase)

	// Enter input mode by pressing 'a'
	model, _ = model.Update(testor.KeyMsgRune('a'))
	require.True(t, model.databaseInput.Focused(), "Should be in input mode after pressing 'a'")

	// Test typing letters that might conflict with navigation
	testLetters := []rune{'k', 'a', 'g', 'j', 'h', 'l'}

	for _, letter := range testLetters {
		initialLength := len(model.databaseInput.Value())
		model, _ = model.Update(testor.KeyMsgRune(letter))

		// Check if letter was added to input
		assert.Equal(t, initialLength+1, len(model.databaseInput.Value()),
			"Letter '%c' was not added to input. Input: '%s'", letter, model.databaseInput.Value())

		// Verify the letter is actually the one we typed
		value := model.databaseInput.Value()
		if len(value) > 0 {
			assert.Equal(t, byte(letter), value[len(value)-1],
				"Last character should be '%c'", letter)
		}

		// Make sure we're still in input mode
		assert.True(t, model.databaseInput.Focused(),
			"Should still be in input mode after typing '%c'", letter)
	}

	// Final check - input should contain all the letters except the first 'a' which was used to enter input mode
	expectedInput := "kagjhl"
	assert.Equal(t, expectedInput, model.databaseInput.Value())
}

func TestNavigationKeysDisabledInInputMode(t *testing.T) {
	model := NewFileSelectModel(types.DatabaseList{
		Databases: []types.Database{
			{Name: "test1.kdbx", Path: "/path1"},
			{Name: "test2.kdbx", Path: "/path2"},
		},
	}, unlockDatabase)

	// Enter input mode
	model, _ = model.Update(testor.KeyMsgRune('a'))
	require.True(t, model.databaseInput.Focused(), "Should be in input mode")

	initialCursor := model.cursor

	// Test navigation keys that should NOT work in input mode
	navigationKeys := []tea.KeyType{
		tea.KeyUp,
		tea.KeyDown,
	}

	for _, key := range navigationKeys {
		model, _ = model.Update(tea.KeyMsg{Type: key})

		// Cursor should not change when in input mode
		assert.Equal(t, initialCursor, model.cursor,
			"Cursor should not change in input mode for key %v", key)

		// Should still be in input mode
		assert.True(t, model.databaseInput.Focused(),
			"Should still be in input mode after pressing %v", key)
	}

	// Test vim-style navigation keys that should be treated as regular input
	vimKeys := []rune{'j', 'k', 'h', 'l'}

	for _, key := range vimKeys {
		initialLength := len(model.databaseInput.Value())
		initialCursor := model.cursor

		model, _ = model.Update(testor.KeyMsgRune(key))

		// Should add to input text
		assert.Equal(t, initialLength+1, len(model.databaseInput.Value()),
			"Vim key '%c' should be added as input, not used for navigation", key)

		// Cursor position should not change for navigation
		assert.Equal(t, initialCursor, model.cursor,
			"Cursor should not move when typing '%c' in input mode", key)
	}
}

func TestInputModeEscapeBehavior(t *testing.T) {
	model := NewFileSelectModel(types.DatabaseList{}, unlockDatabase)

	// Enter input mode
	model, _ = model.Update(testor.KeyMsgRune('a'))
	require.True(t, model.databaseInput.Focused(), "Should be in input mode")

	// Type some text including problematic letters
	testText := "kagapass_database"
	for _, char := range testText {
		model, _ = model.Update(testor.KeyMsgRune(char))
	}

	assert.Equal(t, testText, model.databaseInput.Value())

	// Exit input mode with Esc
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyEsc})

	assert.False(t, model.databaseInput.Focused(), "Should exit input mode with Esc")
	assert.Empty(t, model.databaseInput.Value(), "Input text should be cleared on Esc")
}

func TestNavigationWorksWhenNotInInputMode(t *testing.T) {
	model := NewFileSelectModel(types.DatabaseList{
		Databases: []types.Database{
			{Name: "test1.kdbx", Path: "/path1"},
			{Name: "test2.kdbx", Path: "/path2"},
			{Name: "test3.kdbx", Path: "/path3"},
		},
	}, unlockDatabase)

	// Test vim-style navigation works in normal mode
	initialCursor := model.cursor

	// Test 'j' for down
	model, _ = model.Update(testor.KeyMsgRune('j'))
	assert.Equal(t, initialCursor+1, model.cursor, "'j' should move cursor down")

	// Test 'k' for up
	model, _ = model.Update(testor.KeyMsgRune('k'))
	assert.Equal(t, initialCursor, model.cursor, "'k' should move cursor up")

	// Make sure we're not in input mode
	assert.False(t, model.databaseInput.Focused(), "Should not be in input mode during navigation")
}

func TestFileSelectInputModeToggling(t *testing.T) {
	model := NewFileSelectModel(types.DatabaseList{}, unlockDatabase)

	// Initially not in input mode
	assert.False(t, model.databaseInput.Focused(), "Should not be in input mode initially")

	// Enter input mode with 'a'
	model, _ = model.Update(testor.KeyMsgRune('a'))
	assert.True(t, model.databaseInput.Focused(), "Should be in input mode after pressing 'a'")

	// Exit with Esc
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyEsc})
	assert.False(t, model.databaseInput.Focused(), "Should exit input mode with Esc")

	// Enter again
	model, _ = model.Update(testor.KeyMsgRune('a'))
	assert.True(t, model.databaseInput.Focused(), "Should be able to re-enter input mode")
}
