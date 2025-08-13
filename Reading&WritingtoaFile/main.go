package main

import (
	fileOps "bankingApp/fileops"
	// user "bankingApp/models"
	"fmt"
)

func main() {
	// fileOps.ReadingFile()
	var a = 32
	var agePtr *int
	fmt.Println(a)
	agePtr = &a
	divideAge(agePtr)
	fmt.Println(a)
	// var app user.User
	// newUser, err := app.NewUser("Naman", "Srivastava", "27/03/2000")
	// if err != nil {
	// 	return
	// }
	// newUser.PrintUserValues()
	// newUser.ClearNames()
	// newUser.PrintUserValues()
	//email()
}
func divideAge(agePtr *int) {
	*agePtr = *agePtr / 2
}
