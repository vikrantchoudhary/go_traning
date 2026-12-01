package main

import "fmt"

type paymenter interface {
	pay(amount float32)
	refund(amount float32)
}
type payment struct {
	gateway paymenter
}

func (p payment) makePayment(amount float32) {
	//razorpayPaymentGW := razorpay{}
	//stripeGW := stripe{}
	//razorpay.pay(amount)
	//stripe.pay(amount)
	p.gateway.pay(amount)
}
func (p payment) process_refund(amount float32) {
	p.gateway.refund(amount)
}

type razorpay struct {
}

func (r razorpay) pay(amount float32) {
	fmt.Println("making payment with razorpay", amount)
}
func (r razorpay) refund(amount float32) {
	fmt.Println("refund with razorpay", amount)
}

type stripe struct {
}

func (s stripe) pay(amount float32) {
	fmt.Println("making payment with stripe", amount)
}

type otherPayment struct {
}

func (o otherPayment) pay(amount float32) {
	fmt.Println("making payment with other", amount)
}
func main() {
	razorpayPaymentGw := razorpay{}
	newPayment := payment{
		gateway: razorpayPaymentGw,
	}
	newPayment.process_refund(20)
	newPayment.makePayment(100)
}
