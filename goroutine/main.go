package main

import (
	"fmt"
	"time"
)

func greet(phrase string, done chan bool) {
	fmt.Println("Hello!", phrase)
	done <- true
}

func slowGreet(phrase string, done chan bool) {
	defer close(done)
	time.Sleep(3 * time.Second)
	fmt.Println("Hello!", phrase)
	done <- true
}

func main() {
	done := make(chan bool)
	err := make(chan error)
	//go greet("Nice to meet you!", done)
	//go greet("How are you?", done)
	//go slowGreet("How ... are ... you ...?", done)
	//go greet("I hope you're liking the course!", done)
	//for range done {
	//
	//}

	myBasket := basket{orderId: 23}

	go myBasket.checkPayment(done, err)
	go myBasket.checkStock(done, err)
	go myBasket.checkShipping(done, err)
	for i := 0; i < 3; i++ {
		select {
		case <-done:
			{
				fmt.Println("Done!!!")
			}
		case err := <-err:
			{
				fmt.Println("Error", err)
			}
		}
	}
	close(done)
	close(err)
}
