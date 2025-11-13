# Contributing to Go Expense Tracker

Thank you for your interest in contributing to Go Expense Tracker! This document provides guidelines and instructions for contributing.

## Code of Conduct

By participating in this project, you agree to maintain a respectful and inclusive environment for all contributors.

## How to Contribute

### Reporting Bugs

Before creating a bug report, please check existing issues to avoid duplicates. When creating a bug report, include:

- A clear, descriptive title
- Steps to reproduce the issue
- Expected behavior vs. actual behavior
- Your environment (OS, Go version, etc.)
- Any relevant logs or screenshots

### Suggesting Enhancements

Enhancement suggestions are welcome! Please provide:

- A clear, descriptive title
- Detailed description of the proposed enhancement
- Use cases and benefits
- Any relevant examples or mockups

### Pull Requests

1. **Fork the repository** and create your branch from `main`

```bash
git clone https://github.com/codeforgood-org/go-expense-tracker.git
cd go-expense-tracker
git checkout -b feature/your-feature-name
```

2. **Make your changes**
   - Follow the coding standards (see below)
   - Add tests for new functionality
   - Update documentation as needed

3. **Test your changes**

```bash
# Run tests
make test

# Run with coverage
make test-coverage

# Format code
make fmt

# Run linter
make lint

# Run all checks
make check
```

4. **Commit your changes**

Use clear, descriptive commit messages following the conventional commits format:

```
feat: add export to CSV functionality
fix: correct date parsing in filter command
docs: update README with new examples
test: add tests for storage layer
refactor: simplify expense validation logic
```

5. **Push to your fork**

```bash
git push origin feature/your-feature-name
```

6. **Open a Pull Request**
   - Provide a clear title and description
   - Reference any related issues
   - Ensure all CI checks pass

## Development Setup

### Prerequisites

- Go 1.21 or higher
- Git
- Make (optional but recommended)

### Getting Started

```bash
# Clone the repository
git clone https://github.com/codeforgood-org/go-expense-tracker.git
cd go-expense-tracker

# Install dependencies
go mod download

# Build the project
make build

# Run tests
make test
```

## Coding Standards

### Go Style Guide

- Follow [Effective Go](https://golang.org/doc/effective_go.html)
- Use `gofmt` to format your code
- Use meaningful variable and function names
- Keep functions small and focused
- Add comments for exported functions and types

### Code Organization

```
cmd/             - Application entry points
internal/        - Private application code
  commands/      - CLI command handlers
  models/        - Data models
  storage/       - Data persistence
pkg/            - Public library code
  utils/        - Utility functions
```

### Testing

- Write tests for all new functionality
- Maintain or improve code coverage
- Use table-driven tests where appropriate
- Test both success and error cases

Example test structure:

```go
func TestFeature(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        want    string
        wantErr bool
    }{
        // test cases
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // test implementation
        })
    }
}
```

### Documentation

- Update README.md for user-facing changes
- Add godoc comments for exported functions and types
- Update CHANGELOG.md (if exists) with notable changes

## Project Structure Guidelines

### Adding New Commands

1. Add command handler in `internal/commands/commands.go`
2. Register command in `cmd/expense-tracker/main.go`
3. Add tests in `internal/commands/commands_test.go`
4. Update README.md with usage examples

### Adding New Storage Features

1. Implement in `internal/storage/storage.go`
2. Add tests in `internal/storage/storage_test.go`
3. Update commands to use new features
4. Update documentation

### Adding New Models

1. Define in `internal/models/`
2. Add validation methods
3. Write comprehensive tests
4. Update storage layer if needed

## Review Process

1. All submissions require review before merging
2. Reviewers will check for:
   - Code quality and style
   - Test coverage
   - Documentation completeness
   - Breaking changes
3. Address reviewer feedback promptly
4. Maintain a single commit history (squash if needed)

## Release Process

Maintainers will:

1. Review and merge approved PRs
2. Update version numbers
3. Create release notes
4. Tag releases following semantic versioning

## Getting Help

- Open an issue for questions
- Join discussions in existing issues/PRs
- Check the README.md for basic usage

## License

By contributing, you agree that your contributions will be licensed under the MIT License.

## Recognition

Contributors will be acknowledged in:
- Git commit history
- Release notes (for significant contributions)
- Future CONTRIBUTORS.md file

Thank you for contributing to Go Expense Tracker!
