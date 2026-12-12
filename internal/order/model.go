package order

import (
	"time"
)

type Specifications struct {
	Size        string
	SubjectType string
	Framing     bool
	RushOrder   bool
	Lamination  bool
	DigitalScan bool
}

type Pricing struct {
	Total         int
	DepositPaid   int
	Balance       int
	PaymentStatus string
}

type StatusChange struct {
	Status    string
	ChangedAt time.Time
}

type Order struct {
	OrderID        string
	ClientName     string
	ClientContact  string
	Specifications Specifications
	Pricing        Pricing
	OrderStatus    string
	CreatedAt      time.Time
	StatusHistory  []StatusChange
}
