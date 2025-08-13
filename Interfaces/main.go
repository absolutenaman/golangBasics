package main

import (
	"fmt"
	models "interfaces/models"
)

//Write an interface `Shape` with a method `Area() float64` and implement it for both
//`Circle` and `Rectangle`.
/*
2. Interface Composition
Problem:
Create two interfaces:
type Reader interface { Read() string }
type Writer interface { Write(data string) }
Then create a ReadWriter interface that embeds both.
Implement it for a type FileBuffer.
Goal: Practice embedded interfaces and how a type satisfies multiple automatically.
*/
type Shape interface {
	Area() float64
}
type Reader interface{ Read() string }

type Writer interface{ Write(data string) }

type ReadWriter interface {
	Reader
	Writer
}

func main() {
	var circle Shape
	var rectangle Shape
	var readWriter ReadWriter
	circle = models.Circle{Radius: 3.2}
	rectangle = models.Rectangle{Width: 3.5, Height: 4.5}
	readWriter = models.FileBuffer{Path: "/users/naman.srivastava/file.txt"}
	fmt.Println(rectangle.Area())
	fmt.Println(circle.Area())
	fmt.Println(readWriter.Read())
	readWriter.Write("data.json")

}
