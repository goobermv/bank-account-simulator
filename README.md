# Bank Account Simulator

A command-line banking application written in **Go** that simulates basic banking operations. Users can create multiple bank accounts, manage account balances, and track transaction history.

Account data and transaction records are persisted locally using JSON files.

This project was built for practicing Go backend development fundamentals, application architecture, file handling, error handling, and unit testing.

## Features

- **Account Creation** — Create multiple bank accounts with unique IDs and owner names.
- **Duplicate Account Prevention** — Prevent creating multiple accounts with the same owner name.
- **Balance Inquiry** — Check the current balance of an existing account.
- **Deposit** — Add money to an account.
- **Withdrawal** — Withdraw money from an account, with insufficient funds validation.
- **Transaction History** — View all transactions associated with an account.
- **Transaction Tracking** — Record transaction IDs, types, amounts, account balances, and timestamps.
- **JSON Persistence** — Save and load account data using a local JSON file.
- **Input Validation** — Validate user input and handle application errors.

## Technologies

- **Go** — Main programming language.
- **Standard Library** — `encoding/json`, `os`, `bufio`, `strconv`, `time`, `errors`.
- **JSON** — Local data persistence.
- **Go Testing Package** — Unit testing.

## Project Structure

```text
bank-account-simulator/
│
├── cmd/
│   └── main.go
│
├── data/
│   └── accounts.json
│
├── internal/
│   ├── cli/
│   │   └── menu.go
│   │
│   ├── models/
│   │   ├── account.go
│   │   ├── errors.go
│   │   └── transaction.go
│   │
│   ├── service/
│   │   ├── account_service.go
│   │   ├── transaction_service.go
│   │   └── account_service_test.go
│   │
│   └── storage/
│       └── json_storage.go
│
├── .gitignore
├── go.mod
└── README.md
```

## Architecture

The project follows a layered architecture with separated responsibilities.

| Package | Responsibility |
|---|---|
| `cmd` | Application entry point. |
| `cli` | Handles user input, displays the menu, and processes user actions. |
| `models` | Defines Account and Transaction structures, as well as application errors. |
| `service` | Implements banking business logic, account operations, and transaction creation. |
| `storage` | Handles reading and writing account data to JSON files. |

## Getting Started

### Prerequisites

- Go installed on your machine.

### Installation

Clone the repository:

```bash
git clone https://github.com/goobermv/bank-account-simulator.git
```

Navigate to the project directory:

```bash
cd bank-account-simulator
```

Run the application:

```bash
go run ./cmd
```

## Application Menu

The application provides an interactive command-line interface:

```text
=== Bank Account Simulator ===

Choose an option:
1 - Create new bank account
2 - Get account balance
3 - Deposit
4 - Withdraw
5 - Get account transaction
0 - Exit

Choose an action:
```

### Account Creation

Users can create a new bank account by entering an owner name.

Each account receives:
- A unique account ID.
- An owner name.
- An initial balance of zero.
- An initial account creation transaction.

Account names must be unique.

### Balance Inquiry

Users can retrieve the current balance by entering the account owner's name.

### Deposit

Users can deposit money into an existing account.

The application updates the account balance and records the transaction.

### Withdrawal

Users can withdraw money from an existing account.

**Validation rules:**
- The withdrawal amount cannot be zero.
- The account must have sufficient funds.

### Transaction History

Users can retrieve the transaction history of an account.

Each transaction contains:
- Transaction ID.
- Transaction type (Account Creation, Deposit, or Withdraw).
- Transaction amount.
- Account balance after the operation.
- Transaction date and time.

## Data Persistence

The application uses JSON files to persist account information between program executions.

Account data is stored in:

```text
data/accounts.json
```

The `storage` package provides two main operations:

- `FromJSON()` — Reads and deserializes account data from the JSON file.
- `ToJSON()` — Serializes account data and saves it to the JSON file.

Each account stores its associated transaction history, allowing transaction records to persist alongside account information.

## Testing

The project includes unit tests for the account service.

Run all tests:

```bash
go test ./...
```

Run tests with detailed output:

```bash
go test -v ./...
```

## Learning Objectives

This project focuses on practicing:

- Go structs and methods.
- Pointers and data modification.
- Slices and nested data structures.
- Error handling with the `errors` package.
- Package organization and layered architecture.
- Separation of business logic and user interface.
- JSON serialization and deserialization.
- File operations using the `os` package.
- Working with `time.Time`.
- Unit testing and table-driven tests.
- CLI application development.

## Future Improvements

- [ ] Add validation for negative deposit and withdrawal amounts.
- [ ] Improve input validation and error handling in the CLI.
- [ ] Expand unit test coverage, including successful operations.
- [ ] Introduce repository interfaces to decouple business logic from storage.
- [ ] Add account selection using account IDs.
- [ ] Implement transaction filtering.
- [ ] Add account deletion.
- [ ] Improve monetary precision by using integer-based currency representation.

## License

This project is created for educational purposes.