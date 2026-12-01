package main

import "fmt"

type OrderStatus int

const (
	confirmed OrderStatus = iota
	procesing
	delievered
	failed
	denined
)

func changeOrderStatus(status OrderStatus) {
	fmt.Println("changing order status ", status)
}
func main() {
	changeOrderStatus(confirmed)
}
