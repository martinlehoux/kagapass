package models

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/martinlehoux/kagapass/internal/clipboard"
	"github.com/martinlehoux/kagapass/internal/testor"
	"github.com/martinlehoux/kagapass/internal/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var unlockDatabase = &UnlockDatabase{
	keepassLoader: nil,
	secretStore:   nil,
}

func TestFileSelectModelWithDatabases(t *testing.T) {
	dbList := types.DatabaseList{
		Databases: []types.Database{
			{Name: "test1.kdbx", Path: "/path/to/test1.kdbx"},
			{Name: "test2.kdbx", Path: "/path/to/test2.kdbx"},
		},
		LastUsed: "/path/to/test1.kdbx",
	}

	model := NewFileSelectModel(dbList, unlockDatabase)
	assert.Len(t, model.databases.Databases, 2)
}

func TestFileSelectModelNavigation(t *testing.T) {
	dbList := types.DatabaseList{
		Databases: []types.Database{
			{Name: "test1.kdbx", Path: "/path/to/test1.kdbx"},
			{Name: "test2.kdbx", Path: "/path/to/test2.kdbx"},
			{Name: "test3.kdbx", Path: "/path/to/test3.kdbx"},
		},
	}

	model := NewFileSelectModel(dbList, unlockDatabase)

	// Test down navigation
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
	assert.Equal(t, 1, model.cursor)

	// Test up navigation
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyUp})
	assert.Equal(t, 0, model.cursor)

	// Test up at beginning (should stay at 0)
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyUp})
	assert.Equal(t, 0, model.cursor)

	// Move to end
	model.cursor = 2
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
	assert.Equal(t, 2, model.cursor)
}

func TestFileSelectModelInputMode(t *testing.T) {
	model := NewFileSelectModel(types.DatabaseList{}, unlockDatabase)

	// Enter input mode
	model, _ = model.Update(testor.KeyMsgRune('a'))
	assert.True(t, model.databaseInput.Focused())

	assert.Empty(t, model.status.Render())

	// Type some text
	model, _ = model.Update(testor.KeyMsgRune('t'))
	model, _ = model.Update(testor.KeyMsgRune('e'))
	model, _ = model.Update(testor.KeyMsgRune('s'))
	model, _ = model.Update(testor.KeyMsgRune('t'))

	assert.Equal(t, "test", model.databaseInput.Value())

	// Test backspace
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	assert.Equal(t, "tes", model.databaseInput.Value())

	// Exit input mode with Esc
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyEsc})
	assert.False(t, model.databaseInput.Focused())

	assert.Empty(t, model.databaseInput.Value())
}

func TestFileSelectModelView(t *testing.T) {
	model := NewFileSelectModel(types.DatabaseList{}, unlockDatabase)

	view := model.View()
	assert.NotEmpty(t, view)
	assert.Contains(t, view, "KagaPass")

	// Test with databases
	dbList := types.DatabaseList{
		Databases: []types.Database{
			{Name: "test.kdbx", Path: "/path/to/test.kdbx"},
		},
	}

	model = NewFileSelectModel(dbList, unlockDatabase)
	view = model.View()

	assert.Contains(t, view, "test.kdbx")
}

func TestSearchModelSearch(t *testing.T) {
	model := NewSearchModel(clipboard.New(), []types.Entry{
		{Title: "GitHub Personal", Username: "user1"},
		{Title: "Gmail", Username: "user2"},
		{Title: "GitHub Work", Username: "user3"},
	}, func(entry types.Entry) {}, "test")

	// Search for "github"
	model.searchInput = "github"
	model.search()

	assert.Len(t, model.filteredItems, 2)

	// Search for something that doesn't exist
	model.searchInput = "nonexistent"
	model.search()

	assert.Empty(t, model.filteredItems)

	// Empty search should return no results
	model.searchInput = ""
	model.search()

	assert.Empty(t, model.filteredItems)
}

func TestSearchModelNavigation(t *testing.T) {
	model := NewSearchModel(clipboard.New(), []types.Entry{
		{Title: "Entry1", Username: "user1"},
		{Title: "Entry2", Username: "user2"},
		{Title: "Entry3", Username: "user3"},
	}, func(entry types.Entry) {}, "")

	model.searchInput = "entry"
	model.search()

	// Should have 3 results
	assert.Len(t, model.filteredItems, 3)

	// Test navigation
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
	assert.Equal(t, 1, model.cursor)

	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyUp})
	assert.Equal(t, 0, model.cursor)
}

func TestDetailsModelView(t *testing.T) {
	entry := types.Entry{
		Title:    "Test Entry",
		Username: "testuser",
		Password: "testpass",
		URL:      "https://example.com",
		Notes:    "Test notes",
		Group:    "Test/Group",
	}
	model := NewDetailsModel(clipboard.New(), entry)

	// Test view with entry
	view := model.View()

	assert.Contains(t, view, entry.Title)
	assert.Contains(t, view, entry.Username)

	// Password should be masked
	assert.NotContains(t, view, entry.Password, "Password should not appear in plain text")
	assert.Contains(t, view, "************")
}

func TestPasswordModelInput(t *testing.T) {
	model := &PasswordModel{
		unlockDatabase: unlockDatabase,
	}

	// Type password
	model, _ = model.Update(testor.KeyMsgRune('p'))
	model, _ = model.Update(testor.KeyMsgRune('a'))
	model, _ = model.Update(testor.KeyMsgRune('s'))
	model, _ = model.Update(testor.KeyMsgRune('s'))

	assert.Equal(t, "pass", model.password)

	// Test backspace
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	assert.Equal(t, "pas", model.password)

	// Test clear with Ctrl+L
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyCtrlL})
	assert.Empty(t, model.password)
}

func TestPasswordModelView(t *testing.T) {
	db := types.Database{
		Name: "test.kdbx",
		Path: "/path/to/test.kdbx",
	}
	model := NewPasswordModel(unlockDatabase, func() {}, db)

	view := model.View()
	assert.Contains(t, view, "Enter Master Password")

	view = model.View()
	assert.Contains(t, view, "test.kdbx")

	// Type some password
	model.password = "secret"
	view = model.View()

	// Password should be masked
	assert.NotContains(t, view, "secret", "Password should not appear in plain text")
	assert.Contains(t, view, "••••••")
}

func TestAppModelEscKeyInDatabaseSelection(t *testing.T) {
	// Create temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "kagapass-esc-test-")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	// Override home directory for testing
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", originalHome)

	// Create app model (starts on file selection screen)
	app, err := NewAppModel()
	require.NoError(t, err)

	// Should start on file selection screen
	view := app.View()
	assert.NotEmpty(t, view)

	// Press Esc - should quit the application
	newModel, cmd := app.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// Check if quit command was returned
	if assert.NotNil(t, cmd) {
		// Execute the command to see what message it returns
		msg := cmd()
		quitMsg := tea.Quit()
		assert.Equal(t, quitMsg, msg, "Expected tea.Quit message when pressing Esc on file selection screen")
	}

	// Model should be updated
	assert.NotNil(t, newModel)
}

func TestSessionPersistence(t *testing.T) {
	// Create temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "kagapass-session-test-")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	// Override home directory for testing
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", originalHome)

	// Create a mock database list with last used
	configDir := filepath.Join(tmpDir, ".config", "kagapass")
	err = os.MkdirAll(configDir, 0o755)
	require.NoError(t, err)

	// Create databases.json with a last used database
	dbList := types.DatabaseList{
		Databases: []types.Database{
			{
				Name:         "test.kdbx",
				Path:         "/path/to/test.kdbx",
				LastAccessed: time.Now(),
			},
			{
				Name:         "real.kdbx",
				Path:         "/path/to/real.kdbx",
				LastAccessed: time.Now().Add(-1 * time.Hour),
			},
		},
		LastUsed: "/path/to/test.kdbx", // Last used was the test database
	}

	data, err := json.MarshalIndent(dbList, "", "  ")
	require.NoError(t, err)

	dbPath := filepath.Join(configDir, "databases.json")
	err = os.WriteFile(dbPath, data, 0o600)
	require.NoError(t, err)

	// Create app model - should load the database list
	app, err := NewAppModel()
	require.NoError(t, err)

	// Initialize the app - should trigger automatic unlock attempt
	cmd := app.Init()
	if assert.NotNil(t, cmd, "Expected Init() to return a command to unlock last used database") {
		// Execute the command to see what message it returns
		cmd()

		// TODO: This should be TryKeyringUnlockMsg for the test.kdbx database
		// if unlockMsg, ok := msg.(TryKeyringUnlockMsg); ok {
		// 	assert.NotNil(t, unlockMsg.Database, "Expected database in TryKeyringUnlockMsg")
		// 	if unlockMsg.Database != nil {
		// 		assert.Equal(t, "/path/to/test.kdbx", unlockMsg.Database.Path)
		// 	}
		// } else {
		// 	t.Errorf("Expected TryKeyringUnlockMsg, got %T", msg)
		// }
	}
}

func TestDatabaseUnlockFlow(t *testing.T) {
	// Create temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "kagapass-unlock-test-")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	// Override home directory for testing
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", originalHome)

	// Create config directory
	configDir := filepath.Join(tmpDir, ".config", "kagapass")
	err = os.MkdirAll(configDir, 0o755)
	require.NoError(t, err, "Failed to create config dir")

	// Create a database list file with a test database
	dbList := types.DatabaseList{
		Databases: []types.Database{
			{
				Name:         "test.kdbx",
				Path:         "/nonexistent/path/test.kdbx",
				LastAccessed: time.Now(),
			},
		},
		LastUsed: "", // Don't auto-unlock on init
	}

	dbListJSON, err := json.Marshal(dbList)
	require.NoError(t, err)

	err = os.WriteFile(filepath.Join(configDir, "databases.json"), dbListJSON, 0o644)
	require.NoError(t, err)

	// Create empty config file
	configJSON := `{"clipboard_clear_seconds": 30}`
	err = os.WriteFile(filepath.Join(configDir, "config.json"), []byte(configJSON), 0o644)
	require.NoError(t, err)

	// Create app model
	app, err := NewAppModel()
	require.NoError(t, err)

	// Step 1: Press Enter on the first database (simulates user selecting database)
	app1, cmd1 := app.Update(tea.KeyMsg{Type: tea.KeyEnter})

	if !assert.NotNil(t, cmd1, "Expected command from Enter key") {
		return
	}

	// Execute the command - this triggers unlockDatabase.Handle()
	// Since there's no password in keyring and no password provided, it should fail
	msg1 := cmd1()

	// Step 2: Handle the resulting message (should be DatabaseUnlockFailed)
	_, ok := msg1.(DatabaseUnlockFailed)
	if !assert.True(t, ok, "Expected DatabaseUnlockFailed message, got %T", msg1) {
		return
	}

	app2, cmd2 := app1.Update(msg1)

	// Verify we switched to password input screen
	view := app2.View()
	assert.Contains(t, view, "Enter Master Password")
	assert.Contains(t, view, "test.kdbx")

	// Verify the unlock flow is working correctly:
	// 1. Enter key pressed on database
	// 2. UnlockDatabase.Handle() called with empty password
	// 3. No stored password found, returns DatabaseUnlockFailed
	// 4. App switches to password screen

	// Verify cmd2 is nil (no further commands after screen switch)
	assert.Nil(t, cmd2)
}
