package orders

import "time"

type Customer struct {
	name  string
	phone string
}
type Order struct {
	id        int
	amount    float32
	status    string
	createdAt time.Time
	Customer  Customer
}

func NewCustomer(name string, phone string) *Customer {
	customer := Customer{
		name:  name,
		phone: phone,
	}
	return &customer
}

// convention alternative of constructor
func NewOrder(id int, amount float32, status string, customer Customer) *Order {
	nOrder := Order{
		id:       id,
		amount:   amount,
		status:   status,
		Customer: customer,
	}
	return &nOrder
}
func (o *Order) ChangeStatus(status string) {
	o.status = status
}
func (o Order) GetAmount() float32 {
	return o.amount
}
