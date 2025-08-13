package main

import (
	"fmt"
	"github.com/Pallinder/go-randomdata"
	model "notesApp/models"
)

type reader interface {
	UserInput() error
}
type saver interface {
	Save(string) error
}

func main() {
	fmt.Println("Welcome to Naman's Notes taking App")
	fmt.Println(randomdata.IpV4Address())
	var notes *model.Note
	var todos *model.Todo
	notes = &model.Note{}
	todos = &model.Todo{}
	notes.New("book titile", "book description")
	fmt.Println(notes)
	Read(notes)
	Read(todos)
	Save("notes.txt", notes)
	Save("todos.txt", todos)
	var a *float64
	var b float64
	b = 11.00
	a = &b
	fmt.Println(*a)
	subtract(2, 32)
}
func Read(r reader) {

	err := r.UserInput()
	if err != nil {
		panic("err reading data from terminal")
	}
}
func Save(filepath string, s saver) {
	err := s.Save(filepath)
	if err != nil {
		panic("error saving data")
	}
}

//func addGenerics(a, b any) any {
//	aisInt, ok := a.(int)
//	bisInt, ok := b.(int)
//	if ok {
//		return aisInt + bisInt
//	}
//	return 0
//}

func subtract(a, b interface{}) {
	//switch a {
	//case a.(int):
	//	fmt.Println(b.(int) - a.(int))
	//default:
	//	fmt.Println("Type not suitable for subtraction")
	//}
	integerA, ok := a.(int)
	if !ok {
		panic("")
	}
	integerB, ok := b.(int)
	if !ok {
		panic("")
	}
	fmt.Println(integerB - integerA)
}
