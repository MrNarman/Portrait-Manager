# Portrait Manager

A Go-based order management system for a portrait commission business.

Portrait Manager is the second-generation implementation of my original [Portrait Order Tracker](https://github.com/MrNarman/portrait-order-tracker), which was built using Python and JSON file storage.

The project is being rebuilt in Go with a stronger emphasis on clean architecture, separation of concerns, maintainability, data integrity, and software engineering principles.

The long-term goal is to develop a complete order management application that can support multiple interfaces, including a CLI, HTTP API, and eventually a graphical user interface (GUI), without duplicating its core business logic.

---

## Table of Contents

- [Project Vision](#project-vision)
- [Features](#features)
- [Architecture](#architecture)
- [Project Structure](#project-structure)
- [Data Model](#data-model)
- [Business Rules](#business-rules)
- [Technical Improvements](#technical-improvements)
- [Getting Started](#getting-started)
- [Development Roadmap](#development-roadmap)
- [Future Direction](#future-direction)
- [Related Project](#related-project)

---

## Project Vision

Portrait Manager aims to provide a reliable way to manage portrait commission orders from the initial client inquiry to final delivery.

The application will manage:

- Client information and portrait specifications.
- Order creation and unique identification.
- Automatic pricing based on portrait specifications and additional services.
- Order status and progress history.
- Deposits, payments, and outstanding balances.
- Order searching and filtering.
- Business summaries and dashboard statistics.

Beyond reproducing the original Python application, this version aims to improve the underlying architecture, data handling, validation, testing, and extensibility.

---

## Features

The following features describe the intended functionality of the completed application.

### Order Management

- [ ] Create new portrait orders.
- [ ] Automatically generate unique order IDs.
- [ ] Capture client information and portrait specifications.
- [ ] Automatically calculate order pricing.
- [ ] Retrieve individual orders.
- [ ] Display all orders.
- [ ] Update order information.
- [ ] Maintain order creation dates and timestamps.

### Order Status Management

- [ ] Track orders through a defined lifecycle.
- [ ] Validate legal status transitions.
- [ ] Record status change history.
- [ ] Prevent invalid modifications to terminal order states.

Order lifecycle:

`INQUIRY → CONFIRMED → IN_PROGRESS → COMPLETED → DELIVERED`

`CANCELLED` is a separate terminal state reached through permitted transitions.

### Pricing

- [ ] Maintain a centralised pricing table.
- [ ] Calculate prices based on portrait size and subject type.
- [ ] Support additional services such as:
  - Framing.
  - Rush orders.
  - Lamination.
  - Digital scans.
- [ ] Validate pricing combinations.

### Payment Management

- [ ] Record deposits and subsequent payments.
- [ ] Track individual payment transactions.
- [ ] Automatically calculate outstanding balances.
- [ ] Determine payment status.
- [ ] Validate payment amounts.
- [ ] Maintain payment history.

Payment statuses:

- `UNPAID`
- `DEPOSIT`
- `PAID`

### Search and Filtering

- [ ] Search orders by order ID.
- [ ] Search by client name.
- [ ] Filter orders by status.
- [ ] Combine multiple search and filtering criteria.
- [ ] Support case-insensitive searches.

### Dashboard and Business Insights

- [ ] Display total order count.
- [ ] Display orders grouped by status.
- [ ] Calculate total revenue received.
- [ ] Calculate outstanding balances.
- [ ] Provide summaries of completed and pending orders.

---

## Architecture

The application follows a layered architecture, separating user interaction, business logic, domain models, and data persistence.

Each layer has a defined responsibility.

| Component | Responsibility |
|---|---|
| `cmd/api/main.go` | Application entry point and dependency initialisation. |
| `handler/` | Handles user interaction, input, and presentation. |
| `service.go` | Coordinates application operations and enforces business workflows. |
| `model.go` | Defines domain structures, pricing rules, validation, and order-related business rules. |
| `storage/` | Handles data persistence and retrieval. |
| `data/` | Contains the application's JSON data files. |

### Architectural Principles

**Separation of Concerns**

Each component should have one primary responsibility. Business logic should not be mixed with terminal presentation or file operations.

**Dependency Injection**

Application dependencies should be created and connected at the application entry point rather than constructed independently throughout the application.

**Repository Pattern**

The service layer should interact with a repository interface rather than depend directly on JSON file operations.

This makes it possible to replace JSON storage with SQLite or PostgreSQL without rewriting the core business logic.

**Interface Independence**

The core order-management functionality should not depend on the interface through which the application is accessed.

A CLI, HTTP API, or future GUI should be able to use the same underlying business services.

**Testability**

Business rules should be independently testable without requiring terminal interaction or actual file operations.

---

## Project Structure

### Current working structure

```text
Portrait-Manager/
│
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   └── order/
│       ├── handler/
│       │   └── handler.go
│       │
│       ├── storage/
│       │   └── repository.go
│       │
│       ├── model.go
│       └── service.go
│
├── data/
│   └── orders.json
│
├── .gitattributes
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

### Intended responsibilities

- **`cmd/api/`**: Starts and initialises the application.
- **`internal/order/handler/`**: Handles interaction with the application.
- **`internal/order/storage/`**: Implements data persistence.
- **`internal/order/model.go`**: Defines order-related domain structures and rules.
- **`internal/order/service.go`**: Implements order and payment operations.
- **`data/`**: Stores persistent application data.

The structure will evolve as the application grows. New packages should be introduced when they provide a clear architectural benefit.

---

## Data Model

The application will use structured Go types instead of loosely structured dictionaries.

An order is expected to contain the following information:

| Category | Information |
|---|---|
| Identity | Order ID and creation date |
| Client | Client name and contact information |
| Specifications | Portrait size, subject type, and add-ons |
| Pricing | Total price, amount paid, and outstanding balance |
| Payment | Payment status and transaction history |
| Order status | Current status and status history |

Related information will be represented using nested Go structs where appropriate.

JSON struct tags will define the persisted JSON field names.

### Data Persistence

The initial implementation will use JSON file storage.

The intended data file is:

`data/orders.json`

The data format will be designed to support:

- A collection of orders.
- Metadata such as the last generated order number.
- A schema version for future data format changes.

The storage layer should handle missing files, invalid JSON, and file access errors safely.

Corrupted data should never be silently replaced with an empty dataset.

---

## Business Rules

The application will enforce consistent business rules independently of the interface.

### Order Management

- Every order must have a unique identifier.
- Required client and specification fields must be validated.
- New orders should receive an initial status and creation timestamp.
- Status changes must follow permitted transitions.

### Pricing

- Pricing calculations should be centralised.
- Unsupported pricing combinations must be rejected.
- Additional services should be included in the final price calculation.

### Payments

- Payments must be positive amounts.
- Payments should not exceed the outstanding balance unless a future refund or overpayment workflow explicitly supports it.
- Outstanding balances should be calculated from the order total and recorded payments.
- Payment status should reflect the actual payment state.

### Data Integrity

- Failed persistence operations should return meaningful errors.
- Existing records should be protected against accidental data loss.
- Order IDs must remain unique across application restarts.

---

## Technical Improvements

Compared with the original Python implementation, the Go version aims to introduce the following improvements.

### Go Language and Architecture

- Strongly typed domain models.
- Structs and interfaces for clear component boundaries.
- Repository interfaces for interchangeable storage implementations.
- Dependency injection.
- Idiomatic error handling.
- Appropriate package visibility and encapsulation.

### Testing

- Unit tests for pricing calculations.
- Unit tests for order validation.
- Unit tests for status transitions.
- Unit tests for payment calculations.
- Integration tests for repository operations.
- Tests for error conditions and edge cases.

### Reliability

- Safe JSON file operations.
- Duplicate order ID prevention.
- Invalid input handling.
- Data integrity checks.
- Protection against accidental overwriting of corrupted data.
- Appropriate concurrency protection for file operations.

---

## Getting Started

### Prerequisites

- Go installed.
- Git installed.

### Clone the repository

```bash
git clone https://github.com/MrNarman/Portrait-Manager.git
cd Portrait-Manager
```

### Run the application

From the project root:

```bash
go run ./cmd/api
```

The same Go command works on Windows and Linux.

---

## Development Roadmap

The following roadmap represents the planned development sequence.

### Phase 1: Foundation and Data Modelling

- [ ] Define the core order structures.
- [ ] Define client and portrait specification structures.
- [ ] Define pricing and payment structures.
- [ ] Implement JSON struct tags.
- [ ] Establish domain validation rules.
- [ ] Define the repository interface.

### Phase 2: Data Persistence

- [ ] Implement the JSON repository.
- [ ] Load orders from `orders.json`.
- [ ] Save orders to `orders.json`.
- [ ] Handle missing data files.
- [ ] Handle malformed or corrupted JSON safely.
- [ ] Implement safe file operations.
- [ ] Maintain order metadata and ID generation.

### Phase 3: Order Management

- [ ] Implement order creation.
- [ ] Implement automatic order ID generation.
- [ ] Implement order retrieval.
- [ ] Implement order listing.
- [ ] Implement order updates.
- [ ] Implement order status management.
- [ ] Implement status history.
- [ ] Add input validation.

### Phase 4: Pricing and Payment Management

- [ ] Implement pricing rules.
- [ ] Implement automatic price calculation.
- [ ] Implement payment recording.
- [ ] Implement payment transaction history.
- [ ] Implement balance calculations.
- [ ] Implement payment status management.

### Phase 5: Search, Filtering, and Dashboard

- [ ] Implement order search.
- [ ] Implement status filtering.
- [ ] Implement combined search and filtering.
- [ ] Implement dashboard statistics.
- [ ] Implement revenue and outstanding balance summaries.

### Phase 6: Testing and Hardening

- [ ] Add unit tests.
- [ ] Add integration tests.
- [ ] Test invalid inputs and edge cases.
- [ ] Improve error handling.
- [ ] Verify data integrity.
- [ ] Review architecture and package responsibilities.

### Phase 7: API and GUI Development

- [ ] Introduce an HTTP API.
- [ ] Implement HTTP handlers.
- [ ] Expose order-management operations through API endpoints.
- [ ] Connect a graphical user interface.
- [ ] Ensure the GUI uses the same application services.
- [ ] Test the application through different interfaces.

---

## Future Direction

The long-term architectural goal is to support multiple interfaces and storage implementations without duplicating business logic.

Potential future extensions include:

- **HTTP API:** Expose order-management functionality to external clients.
- **GUI:** Provide a graphical interface for managing orders and payments.
- **Database:** Introduce SQLite or PostgreSQL for more robust persistence and multi-user support.
- **Reporting:** Generate business reports and financial summaries.
- **Notifications:** Notify clients about order progress and payment updates.
- **Authentication and authorisation:** Support multiple users with appropriate access permissions.

These are future possibilities, not features currently implemented.

---

## Related Project

**Original Python implementation:** [Portrait Order Tracker](https://github.com/MrNarman/portrait-order-tracker)

The original project established the core business requirements and introduced the layered architecture that this Go implementation builds upon.

---

## Project Status

**Currently in development.**

The initial Go implementation establishes the order structure, CLI input, and in-memory order collection.

JSON persistence, complete business logic, testing, and the additional features outlined in this README are planned development milestones.

This project is both a practical order-management application and a continued exercise in building maintainable, reliable software using Go.