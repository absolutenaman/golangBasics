package main

import (
	"errors"
	"fmt"
	"time"
)

type basket struct {
	orderId int `json:"order_id"`
}

func (c *basket) checkPayment(done chan bool, err chan error) {
	time.Sleep(2 * time.Second)
	fmt.Println("Payment recieved on the merchant account")
	done <- true
}
func (c *basket) checkShipping(done chan bool, err chan error) {
	time.Sleep(5 * time.Second)
	err <- errors.New("check shipping downstream api is down")
	fmt.Println("Order can be shipped in 2 days")
}
func (c *basket) checkStock(done chan bool, err chan error) {
	time.Sleep(3 * time.Second)
	fmt.Println("Order is in stock")
	done <- true
}
