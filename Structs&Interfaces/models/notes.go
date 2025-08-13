package models

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

type Note struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

func (u *Note) New(title, description string) {
	u.Title = title
	u.Description = description
}
func (u *Note) Save(filepath string) error {
	jsonConvertedData, _ := json.Marshal(u)
	err := os.WriteFile(filepath, jsonConvertedData, 0644)
	if err != nil {
		fmt.Println(err)
	}
	return nil
}
func (u *Note) DeleteTitle() {
	u.Title = ""
}
func (u *Note) UserInput() error {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("PLease enter the notes title")
	title, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	fmt.Println("PLease enter the notes Description")
	var description string
	description, err = reader.ReadString('\n')
	if err != nil {
		return err
	}
	u.Title = title
	u.Description = description
	return nil
}
