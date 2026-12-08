package main

import (
	"fmt"
)

type Order struct {
	ID           int
	clientName   string
	contact      string
	portraitType string
	price        float64
	status       string
}

func main() {
	currentOrders := []Order{
		{ID: 001, clientName: "Godrick Narman", contact: "0700 512 636", portraitType: "A4-Single", price: 1500.00, status: "In Progress"},
		{ID: 002, clientName: "Jane Doe", contact: "0700 215 363", portraitType: "A3-Family", price: 3500.00, status: "In Progress"},
	}

	fmt.Print(currentOrders[0])
}
