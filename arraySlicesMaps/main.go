package main

import "fmt"

func main() {
	var prices [5]int
	prices[0] = 3
	prices[1] = 2
	prices[2] = 3
	fmt.Println(prices)

	var names [5]string
	names[0] = "Naman"
	names[1] = "Zak"
	names[2] = "Kelly"
	fmt.Println(names)

	slices1 := []int{}
	slices1 = append(slices1, 3)
	slices1 = append(slices1, 2)
	fmt.Println(slices1)
	// make([]data_type,length,capacity)
	slices2 := make([]int, 2, 5)
	slices2 = append(slices2, 3)
	slices2 = append(slices2, 3)
	slices2 = append(slices2, 3)
	slices2 = append(slices2, 3)
	fmt.Println(cap(slices2))
	//fmt.Println(slices2)

	slices3 := prices[:1]
	slices3 = append(slices3, prices[2])
	fmt.Println(slices3)

	map1 := make(map[string]float64)
	map1["Price"] = 4.12
	map1["Cars"] = 2

	map2 := map[string]int{}
	map2["Houses"] = 1
	map2["siblings"] = 2
	fmt.Println(map2)

	// 1) Create a new array (!) that contains three hobbies you have
	// 		Output (print) that array in the command line.
	// 2) Also output more data about that array:
	//		- The first element (standalone)
	//		- The second and third element combined as a new list
	// 3) Create a slice based on the first element that contains
	//		the first and second elements.
	//		Create that slice in two different ways (i.e. create two slices in the end)
	// 4) Re-slice the slice from (3) and change it to contain the second
	//		and last element of the original array.
	// 5) Create a "dynamic array" that contains your course goals (at least 2 goals)
	// 6) Set the second goal to a different one AND then add a third goal to that existing dynamic array
	// 7) Bonus: Create a "Product" struct with title, id, price and create a
	//		dynamic list of products (at least 2 products).
	//		Then add a third product to the existing list of products.
}
