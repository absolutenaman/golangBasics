package models

import (
	"errors"
	"fmt"
)

type User struct {
	firstName string
	lastName  string
	dob       string
}

func (*User) NewUser(firstName, lastName, dob string) (User, error) {
	if firstName == "" {
		return User{}, errors.New("validation failure")
	}
	return User{
		firstName,
		lastName,
		dob,
	}, nil
}
func (u *User) PrintUserValues() {
	fmt.Println(u.firstName, u.lastName, u.dob)
}
func (u *User) ClearNames() {
	u.firstName = ""
	u.lastName = ""
}