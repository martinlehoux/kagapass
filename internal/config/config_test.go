package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/martinlehoux/kagapass/internal/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadConfigDefault(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "kagapass-test-")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", originalHome)

	manager, err := New()
	require.NoError(t, err)

	config, err := manager.LoadConfig()
	require.NoError(t, err)

	// Check default values
	expectedDefault := types.DefaultConfig()
	assert.Equal(t, expectedDefault.ClipboardClearSeconds, config.ClipboardClearSeconds)
	assert.Equal(t, expectedDefault.SearchDebounceMs, config.SearchDebounceMs)
	assert.Equal(t, expectedDefault.MaxSearchResults, config.MaxSearchResults)
}

func TestSaveAndLoadConfig(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "kagapass-test-")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", originalHome)

	manager, err := New()
	require.NoError(t, err)

	// Create custom config
	customConfig := types.Config{
		ClipboardClearSeconds: 60,
		SearchDebounceMs:      200,
		MaxSearchResults:      100,
		SessionTimeoutHours:   24,
		DefaultDatabasePath:   "/test/path",
	}

	// Save config
	err = manager.SaveConfig(customConfig)
	require.NoError(t, err)

	// Load config
	loadedConfig, err := manager.LoadConfig()
	require.NoError(t, err)

	// Verify values
	assert.Equal(t, customConfig.ClipboardClearSeconds, loadedConfig.ClipboardClearSeconds)
	assert.Equal(t, customConfig.DefaultDatabasePath, loadedConfig.DefaultDatabasePath)
}

func TestLoadDatabaseListEmpty(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "kagapass-test-")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", originalHome)

	manager, err := New()
	require.NoError(t, err)

	dbList, err := manager.LoadDatabaseList()
	require.NoError(t, err)

	assert.Empty(t, dbList.Databases)
	assert.Empty(t, dbList.LastUsed)
}

func TestSaveAndLoadDatabaseList(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "kagapass-test-")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", originalHome)

	manager, err := New()
	require.NoError(t, err)

	// Create test database list
	testDB := types.Database{
		Name: "test.kdbx",
		Path: "/path/to/test.kdbx",
	}

	dbList := types.DatabaseList{
		Databases: []types.Database{testDB},
		LastUsed:  testDB.Path,
	}

	// Save database list
	err = manager.SaveDatabaseList(dbList)
	require.NoError(t, err)

	// Load database list
	loadedList, err := manager.LoadDatabaseList()
	require.NoError(t, err)

	// Verify values
	assert.Len(t, loadedList.Databases, 1)
	assert.Equal(t, testDB.Name, loadedList.Databases[0].Name)
	assert.Equal(t, testDB.Path, loadedList.LastUsed)
}

func TestCorruptedConfigFile(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "kagapass-test-")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", originalHome)

	manager, err := New()
	require.NoError(t, err)

	// Write corrupted JSON to config file
	configPath := filepath.Join(tmpDir, ".config", "kagapass", "config.json")
	err = os.WriteFile(configPath, []byte("invalid json{"), 0o644)
	require.NoError(t, err)

	// Should return default config when file is corrupted
	config, err := manager.LoadConfig()
	assert.Error(t, err)

	// Should still have some default values even on error
	expectedDefault := types.DefaultConfig()
	assert.Equal(t, expectedDefault.ClipboardClearSeconds, config.ClipboardClearSeconds)
}
