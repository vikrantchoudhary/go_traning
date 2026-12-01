package main

import (
	"fmt"

	"github.com/vikrantchoudhary/go_training/structs/orders"
)

/*type order struct {
	id        int
	amount    float32
	status    string
	createdAt time.Time //nanosecond
}

// convention alternative of constructor
func newOrder(id int, amount float32, status string) *order {
	nOrder := order{
		id:     id,
		amount: amount,
		status: status,
	}
	return &nOrder
}

// receiever attach to our status
func (o *order) changeStatus(status string) {
	o.status = status
}
func (o order) getAmount() float32 {
	return o.amount
}*/

func main() {
	customer := orders.NewCustomer("john", "12121212")
	order := orders.NewOrder(1, 55.0, "placed", *customer)
	//order.
	fmt.Println(order)

	/*order1 := Order{
		id:     1,
		amount: 55.0,
		status: "placed",
	}
	order1.createdAt = time.Now()
	order1.changeStatus("confirmed")

	fmt.Println(order1)
	fmt.Println(order1.getAmount())

	order2 := newOrder(5, 10.0, "procesing")
	fmt.Println(order2)

	//inline struct
	language := struct {
		name   string
		isGoog bool
	}{"golang", true}
	fmt.Println(language) */
}
