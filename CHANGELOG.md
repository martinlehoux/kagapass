# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.4.0] - 2026-01-13

### Added
- Custom field display in entry details view

### Changed
- Status messages now auto-discard after timeout
- Test suite refactored to use testify for improved readability

### Fixed
- Test suite fixes and improvements

## [1.3.0] - 2026-01-08

### Changed
- Simplified keyboard shortcut notation in UI footer (Ctrl+X → ^X)

## [1.2.0] - 2026-01-08

### Added
- Word deletion with Ctrl+Backspace/Ctrl+W in search input

### Changed
- Condensed README Core Features and Core Libraries sections for better readability
- Updated README with correct default configuration values

### Fixed
- Ctrl+Backspace now works correctly (detects ctrl+h from terminal)

## [1.1.0] - 2025-08-14

### Added
- Password visibility toggle with Ctrl+P in details view
- Development tools for linting

### Fixed
- Status line layout shift issue

## [1.0.0] - 2025-08-09

### Added
- Initial release
- Multi-database management with persistent file list
- Fuzzy search across KeePass entries
- Secure clipboard integration with auto-clear
- Linux keyring integration for session persistence
- Keyboard-driven interface with Vim-like navigation
- Database file selection and management
- Entry details view with scrollable notes
