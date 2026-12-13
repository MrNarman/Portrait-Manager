package order

import (
	"fmt"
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

	fmt.Print(result)
}
