package order

import (
	"fmt"
	"time"
)

func CreateOrder(clientName, clientContact string, specifications Specifications) Order {
	currentTime := time.Now()
	timestampedID := fmt.Sprintf("ORD-%d", currentTime.UnixNano())

	newOrder := Order{
		OrderID:        timestampedID,
		ClientName:     clientName,
		ClientContact:  clientContact,
		Specifications: specifications,
		OrderStatus:    "INQUIRY",
		CreatedAt:      currentTime,
		StatusHistory: []StatusChange{
			{
				Status:    "INQUIRY",
				ChangedAt: currentTime,
			},
		},
	}

	return newOrder
}
