package main

import (
	"fmt"
)

type OrderDetails struct {
	ID           int
	clientName   string
	contact      string
	portraitType string
	price        int
	status       string
}

func main() {
	currentOrders := []OrderDetails{
		{ID: 001, clientName: "Godrick Narman", contact: "0700 512 636", portraitType: "A4-Single", price: 1500, status: "In Progress"},
		{ID: 002, clientName: "Jane Doe", contact: "0700 215 363", portraitType: "A3-Family", price: 3500, status: "In Progress"},
	}

	newOrder := CreateOrder()
	currentOrders = append(currentOrders, newOrder)

	fmt.Println(currentOrders[:])
}

// CreateOrder collects details for a new order and returns an OrderDetails struct.
func CreateOrder() OrderDetails {
	var clientID int
	var clientName string
	var contact string
	var portraitType string
	var portraitPrice int
	var portraitStatus string

	fmt.Println("===Enter Order Details===")
	fmt.Print("Order ID: ")
	fmt.Scan(&clientID)

	fmt.Print("Client Name: ")
	fmt.Scan(&clientName)

	fmt.Print("Client contact: ")
	fmt.Scan(&contact)

	fmt.Print("Portrait type: ")
	fmt.Scan(&portraitType)

	fmt.Print("Portrait Price: ")
	fmt.Scan(&portraitPrice)

	fmt.Print("Portrait Status: ")
	fmt.Scan(&portraitStatus)

	newOrder := OrderDetails{
		ID:           clientID,
		clientName:   clientName,
		contact:      contact,
		portraitType: portraitType,
		price:        portraitPrice,
		status:       portraitStatus,
	}

	return newOrder
}
