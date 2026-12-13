package order

import (
	"testing"
)

func TestOrderCreation(t *testing.T) {
	name := "Narman"
	contact := "012-233454"

	details := Specifications{
		Size:        "A4",
		SubjectType: "Single",
		Framing:     false,
		RushOrder:   false,
		Lamination:  false,
		DigitalScan: false,
	}

	result := CreateOrder(name, contact, details)

	// Check client details
	if result.ClientName != name {
		t.Errorf("expected client name %s, got %s", name, result.ClientName)
	}

	if result.ClientContact != contact {
		t.Errorf("expected client contact %s, got %s", contact, result.ClientContact)
	}

	// Check order ID
	if result.OrderID == "" {
		t.Error("expected an order ID, got an empty string")
	}

	// Check specifications
	if result.Specifications != details {
		t.Errorf("expected specifications %+v, got %+v", details, result.Specifications)
	}

	// Check initial order status
	if result.OrderStatus != "INQUIRY" {
		t.Errorf("expected order status INQUIRY, got %s", result.OrderStatus)
	}

	// Check creation timestamp
	if result.CreatedAt.IsZero() {
		t.Error("expected creation timestamp, got zero value")
	}

	// Check status history
	if len(result.StatusHistory) != 1 {
		t.Fatalf("expected 1 status history entry, got %d", len(result.StatusHistory))
	}

	initialStatus := result.StatusHistory[0]

	if initialStatus.Status != "INQUIRY" {
		t.Errorf("expected initial history status INQUIRY, got %s", initialStatus.Status)
	}

	if !initialStatus.ChangedAt.Equal(result.CreatedAt) {
		t.Errorf("expected history timestamp %v, got %v", result.CreatedAt, initialStatus.ChangedAt)
	}
}
