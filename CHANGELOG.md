# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2025-11-13

### Added
- Initial release with complete project reorganization
- Standard Go project structure (cmd/, internal/, pkg/)
- Comprehensive test suite with full coverage
- Unique ID generation for all expenses
- Expense model with validation
- Thread-safe JSON storage with mutex locks
- CLI commands:
  - `add` - Add new expenses with optional descriptions
  - `list` - List all expenses sorted by date
  - `delete` - Remove expenses by ID
  - `summary` - View category-based summary with percentages
  - `categories` - List all unique categories
  - `filter` - Filter expenses by category
  - `range` - Filter expenses by date range
  - `export` - Export expenses to CSV format
  - `help` - Display help information
  - `version` - Show version information
- Command aliases (del/rm for delete, sum for summary, cats for categories)
- Professional documentation:
  - Comprehensive README with examples
  - CONTRIBUTING.md with development guidelines
  - CODE_OF_CONDUCT.md for community standards
  - Inline code documentation
- Build and development tools:
  - Makefile with build, test, lint, coverage targets
  - GitHub Actions CI/CD workflow
  - Multi-version Go testing (1.21, 1.22, 1.23)
  - golangci-lint integration
  - Security scanning with gosec
- Docker support for containerized deployment
- Enhanced .gitignore with comprehensive exclusions

### Changed
- Migrated from single file to modular architecture
- Replaced deprecated `ioutil` with `os` package
- Improved error handling and validation
- Better separation of concerns

### Breaking Changes
- Complete project restructuring requires rebuild
- Data format remains compatible (JSON)
- Binary location changed from root to `./expense-tracker`

## [0.1.0] - 2025-11-13

### Added
- Initial monolithic implementation
- Basic add and list commands
- JSON file storage
- Simple CLI interface

---

## Versioning Guide

- **MAJOR** version for incompatible API changes
- **MINOR** version for added functionality in a backward compatible manner
- **PATCH** version for backward compatible bug fixes

## Links
- [GitHub Repository](https://github.com/codeforgood-org/go-expense-tracker)
- [Issue Tracker](https://github.com/codeforgood-org/go-expense-tracker/issues)
