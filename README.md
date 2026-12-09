# Portrait Order Tracker

A command-line order management system for a portrait commission business, built with Go.

The project is a self-directed software engineering exercise focused on developing practical Go programming skills while building a functional order management application. Beyond implementing basic CRUD operations, the goal is to explore clean code organization, separation of concerns, data persistence, input validation, and application design.

## Planned Features

The application is being developed to support the following operations:

- **Create orders** — register new portrait commissions with client information, portrait specifications, and pricing details.
- **Track order status** — manage orders through a defined lifecycle (`INQUIRY → CONFIRMED → IN_PROGRESS → COMPLETED → DELIVERED`), with `CANCELLED` as an alternative transition.
- **Record payments** — track deposits, outstanding balances, and payment status (`UNPAID`, `DEPOSIT`, `PAID`).
- **Search and filter** — find orders by order ID, client name, or order status.
- **Dashboard** — display order statistics, total revenue, outstanding balances, and a breakdown of orders by status.

## Architecture

The application is intended to follow a layered architecture, separating responsibilities to keep the code maintainable, testable, and easier to extend.

| Component | Responsibility |
|---|---|
| `main.go` | Application entry point and CLI menu orchestration. |
| `models/` | Defines the order data structures and associated domain rules. |
| `services/` | Handles order creation, retrieval, updates, status transitions, and payment operations. |
| `storage/` | Manages data persistence, including reading and writing JSON files. |
| `display/` | Handles formatting and presenting order information in the terminal. |

The architecture will evolve as the application grows. The intention is to keep business logic independent of terminal interaction and data persistence.

## Data Model

An order is expected to contain the following information:

- **Identity:** Order ID and creation date.
- **Client information:** Client name and contact details.
- **Portrait specifications:** Portrait size, subject type, and additional services.
- **Pricing:** Total price, deposit paid, outstanding balance, and payment status.
- **Order lifecycle:** Current status and status history.

Orders will be persisted in JSON format, allowing information to remain available between application sessions.

## Technology Stack

- **Language:** Go (Golang)
- **Data persistence:** JSON
- **Interface:** Command-line interface (CLI)
- **Version control:** Git and GitHub

## Getting Started

### Prerequisites

- Go installed on your machine.

### Running the application

Clone the repository:

```bash
git clone https://github.com/MrNarman/Portrait-Manager.git
cd Portrait-Manager/cmd/api/
```

Run the application:

```bash
go run .
```

*Note: The application is currently under active development. Available functionality is limited to the features implemented so far.*

## Project Status

<ins>Work in Progress</ins>

The initial implementation focuses on establishing the application's core data structures and order creation workflow.

Currently implemented:

- Order data structure using Go structs.
- Initial in-memory collection of portrait orders using slices.
- CLI-based collection of order information.
- Creation of new orders through a dedicated function.
- Adding newly created orders to the existing order collection.

### Planned Development

- [ ] Complete order creation and input validation.
- [ ] Implement order retrieval and display.
- [ ] Implement order updates and deletion.
- [ ] Introduce order status management and transition validation.
- [ ] Implement payment and balance tracking.
- [ ] Add search and filtering capabilities.
- [ ] Implement JSON file persistence.
- [ ] Develop a CLI dashboard.
- [ ] Introduce automated tests.
- [ ] Improve error handling and edge-case validation.

---

This project is being developed incrementally as an opportunity to apply Go fundamentals to a practical software engineering problem.