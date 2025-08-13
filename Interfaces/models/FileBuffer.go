package models

import "fmt"

type FileBuffer struct {
	Path string
}

func (f FileBuffer) Read() string {
	fmt.Println("reading the file ", f.Path)
	return f.Path
}
func (f FileBuffer) Write(data string) {
	fmt.Println("Writer to the file ", f.Path)
	fmt.Println("Data", data)
}
