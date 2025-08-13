package models

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

type Todo struct {
	Description string `json:"description"`
}

func (u *Todo) New(description string) {
	u.Description = description
}
func (u *Todo) Save(filepath string) error {
	jsonConvertedData, _ := json.Marshal(u)
	err := os.WriteFile(filepath, jsonConvertedData, 0644)
	if err != nil {
		fmt.Println(err)
	}
	return nil
}
func (u *Todo) UserInput() error {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("PLease enter the todo Description")
	var description string
	description, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	u.Description = description
	return nil
}
