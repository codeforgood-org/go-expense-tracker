# Go Expense Tracker

A simple, efficient command-line expense tracking application written in Go.

## Features

- Add expenses with amount, category, and optional description
- List all expenses with totals
- Delete expenses by ID
- View expense summary by category with percentages
- Filter expenses by category
- List all available categories
- Thread-safe data persistence using JSON
- Comprehensive test coverage

## Installation

### From Source

```bash
git clone https://github.com/codeforgood-org/go-expense-tracker.git
cd go-expense-tracker
go build -o expense-tracker ./cmd/expense-tracker
```

### Using Go Install

```bash
go install github.com/codeforgood-org/go-expense-tracker/cmd/expense-tracker@latest
```

## Usage

### Add an Expense

```bash
# Add expense with amount and category
./expense-tracker add 50.00 groceries

# Add expense with description
./expense-tracker add 25.50 transport "Taxi to airport"
./expense-tracker add 120.00 entertainment "Concert tickets"
```

### List All Expenses

```bash
./expense-tracker list
```

Output:
```
📊 All Expenses:
--------------------------------------------------------------------------------
ID: abc123de | $120.00 | entertainment | 2025-11-13 - Concert tickets
ID: def456gh | $25.50 | transport | 2025-11-13 - Taxi to airport
ID: ghi789jk | $50.00 | groceries | 2025-11-13
--------------------------------------------------------------------------------
Total: $195.50
```

### Delete an Expense

```bash
./expense-tracker delete abc123de
# or use short aliases
./expense-tracker del abc123de
./expense-tracker rm abc123de
```

### View Summary by Category

```bash
./expense-tracker summary
# or use short alias
./expense-tracker sum
```

Output:
```
💰 Expense Summary by Category:
------------------------------------------------------------
entertainment        $   120.00 ( 61.5%)
groceries            $    50.00 ( 25.6%)
transport            $    25.50 ( 13.1%)
------------------------------------------------------------
TOTAL                $   195.50
```

### Filter by Category

```bash
./expense-tracker filter groceries
```

### List All Categories

```bash
./expense-tracker categories
# or use short alias
./expense-tracker cats
```

### Help

```bash
./expense-tracker help
# or
./expense-tracker -h
./expense-tracker --help
```

### Version

```bash
./expense-tracker version
# or
./expense-tracker -v
./expense-tracker --version
```

## Project Structure

```
go-expense-tracker/
├── cmd/
│   └── expense-tracker/    # Main application entry point
│       └── main.go
├── internal/               # Private application code
│   ├── commands/          # CLI command handlers
│   │   └── commands.go
│   ├── models/            # Data models
│   │   ├── expense.go
│   │   └── expense_test.go
│   └── storage/           # Data persistence layer
│       ├── storage.go
│       └── storage_test.go
├── pkg/                   # Public library code
│   └── utils/            # Utility functions
│       ├── utils.go
│       └── utils_test.go
├── .gitignore
├── go.mod
├── LICENSE
├── Makefile
└── README.md
```

## Development

### Prerequisites

- Go 1.21 or higher

### Building

```bash
make build
```

### Running Tests

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run tests with verbose output
make test-verbose
```

### Code Quality

```bash
# Format code
make fmt

# Run linter
make lint

# Run all checks (fmt, lint, test)
make check
```

### Installing Locally

```bash
make install
```

## Data Storage

Expenses are stored in a JSON file named `expenses.json` in the current directory. The file is automatically created when you add your first expense.

### Example JSON Structure

```json
[
  {
    "id": "abc123de",
    "amount": 50.00,
    "category": "groceries",
    "description": "Weekly shopping",
    "date": "2025-11-13T10:30:00Z"
  }
]
```

## Testing

The project includes comprehensive unit tests for all packages:

- **Models**: Validates expense data and string formatting
- **Storage**: Tests data persistence, CRUD operations, and filtering
- **Utils**: Verifies ID generation uniqueness and format

Run tests with:
```bash
go test -v ./...
```

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for details.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Roadmap

Future enhancements planned:

- [ ] Date range filtering
- [ ] Export to CSV/Excel
- [ ] Budget tracking and alerts
- [ ] Monthly/yearly reports
- [ ] Multi-currency support
- [ ] Recurring expenses
- [ ] Visual charts and graphs
- [ ] Configuration file support

## Support

For issues, questions, or contributions, please visit the [GitHub repository](https://github.com/codeforgood-org/go-expense-tracker).
