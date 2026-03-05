# KagaPass - KeePass TUI

A Terminal User Interface for KeePass databases focused on efficient password retrieval and workflow optimization.

## Overview

KagaPass is a Go-based TUI application designed for quick access to KeePass databases without the overhead of a GUI. It prioritizes search speed, clipboard integration, and session persistence to streamline password management workflows.

## Core Features

- **Multi-Database Management**: Persistent file list with session continuity - remembers and reopens your last database
- **Fuzzy Search**: Real-time, case-insensitive search across all entries with partial matching
- **Secure Clipboard**: Auto-copy credentials with configurable auto-clear timeout (default: 10s)
- **Session Persistence**: Master passwords stored in Linux keyring - unlock once per session
- **Keyboard-Driven**: Vim-like navigation with single-key shortcuts for all operations

## Keyboard Shortcuts

### File Selection Screen
- `↑/↓` or `j/k`: Navigate file list
- `Enter`: Open selected database
- `a`: Add new database file to list
- `d`: Remove selected file from list
- `Esc`: Quit application

### Main Search Interface
- `Type`: Real-time fuzzy search
- `↑/↓` or `j/k`: Navigate search results
- `Ctrl+B`: Copy username to clipboard
- `Ctrl+C`: Copy password to clipboard
- `Ctrl+P`: Toggle password visibility in details view
- `Enter`: View entry details
- `Esc`: Return to file selection
- `Ctrl+Q`: Quit application
- `Ctrl+L`: Clear search
- `Ctrl+Backspace` or `Ctrl+W`: Delete previous word in search

### Entry Details View
- `Ctrl+B`: Copy username to clipboard
- `Ctrl+C`: Copy password to clipboard
- `Ctrl+P`: Toggle password visibility
- `Esc`: Return to search
- `↑/↓` or `j/k`: Scroll through long notes

## Technical Strategy

### Architecture Overview
The application follows a clean architecture pattern with separate layers for UI, business logic, and data access. This ensures maintainability and testability while keeping the codebase simple and focused.

### Core Libraries

- **[Bubble Tea](https://github.com/charmbracelet/bubbletea)** + **[Lipgloss](https://github.com/charmbracelet/lipgloss)**: TUI framework with styling
- **[gokeepasslib](https://github.com/tobischo/gokeepasslib)**: Pure Go KDBX v3/v4 parser
- **[fuzzy](https://github.com/sahilm/fuzzy)**: Fast fuzzy search with relevance scoring
- **[keyring](https://github.com/99designs/keyring)**: Linux Secret Service integration for password storage
- **[clipboard](https://github.com/atotto/clipboard)**: Cross-platform clipboard with auto-clear support

### Security
- Master passwords never written to disk
- No logging of passwords or search terms

### Error Handling Strategy
- Graceful degradation for missing keyring support
- User-friendly error messages for database issues
- Automatic retry logic for transient failures
- Detailed logging for debugging (non-sensitive data only)

### Testing Approach
- Unit tests for core business logic
- Integration tests with mock KeePass databases
- UI component testing with Bubble Tea test utilities
- Security testing for memory leaks and data exposure

## Technical Requirements

### Dependencies
- Go 1.24+
- Linux keyring support (libsecret)
- KeePass database format support (KDBX)

### File Storage
- **Database List**: `~/.config/kagapass/databases.json`
- **Configuration**: `~/.config/kagapass/config.json`
- **Session Cache**: Linux keyring service

### Security Features
- Master passwords stored in OS keyring only
- No password logging or caching to disk
- Automatic clipboard clearing
- Session timeout configurable (default: until logout)

## Configuration

### Default Settings
```json
{
  "clipboard_clear_seconds": 10,
  "search_debounce_ms": 10,
  "max_search_results": 10,
  "session_timeout_hours": 0,
  "default_database_path": ""
}
```

### Database Configuration
```json
{
  "databases": [
    {
      "name": "personal.kdbx",
      "path": "/home/user/passwords/personal.kdbx",
      "last_accessed": "2024-12-20T14:30:22Z"
    }
  ],
  "last_used": "/home/user/passwords/personal.kdbx"
}
```

## Release Process

1. Update `CHANGELOG.md`:
   - Move items from `[Unreleased]` to new version section `[X.Y.Z] - YYYY-MM-DD`
   - Create new empty `[Unreleased]` section
2. Commit and tag:
   ```bash
   git add CHANGELOG.md
   git commit -m "release: vX.Y.Z"
   git tag vX.Y.Z
   git push origin main
   git push --tags
   ```

## TODO

- [ ] Add entry editing functionality
- [ ] Implement password generation
  - [ ] Basic generation (crypto/rand, 20-char, Ctrl+G in details view, copy to clipboard)
  - [ ] In-memory updates (track modified entries, refresh UI on generation)
  - [ ] Database persistence (save on clean exit, confirmation prompt, no save on crash)
- [ ] Implement TOTP support
- [ ] Implement multi-database search
- [x] Add entry creation functionality
- [x] Add custom field display

Technical debt:
- Backup verification
- Tea Model reference vs value
- fmt.Errorf
- password input
- open previous database

## Resources

- https://github.com/akazukin5151/kpxhs: TUI is good, but search is only at the folder level
