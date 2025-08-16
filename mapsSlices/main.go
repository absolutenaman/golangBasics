package main

import "fmt"

//  1. Create a new array (!) that contains three hobbies you have
//     Output (print) that array in the command line.
//  2. Also output more data about that array:
//     - The first element (standalone)
//     - The second and third element combined as a new list
//  3. Create a slice based on the first element that contains
//     the first and second elements.
//     Create that slice in two different ways (i.e. create two slices in the end)
//  4. Re-slice the slice from (3) and change it to contain the second
//     and last element of the original array.
//  5. Create a "dynamic array" that contains your course goals (at least 2 goals)
//  6. Set the second goal to a different one AND then add a third goal to that existing dynamic array
//  7. Bonus: Create a "Product" struct with title, id, price and create a
//     dynamic list of products (at least 2 products).
//     Then add a third product to the existing list of products.
type Product struct {
	title string
	id    int
	price float64
}

func main() {
	var hobbies = [3]string{"Coding", "Driving", "Singing"}
	fmt.Println(hobbies)
	fmt.Println(hobbies[0], hobbies[1:3])
	fmt.Println(hobbies[0:2])
	slice1 := make([]string, 0)
	slice1 = append(slice1, hobbies[0], hobbies[1])
	fmt.Println(slice1)
	reSliced := []string{hobbies[1], hobbies[2]}
	fmt.Println(reSliced)
	goals := []string{"goals1", "goal2"}
	goals[1] = "randomGoal"
	goals = append(goals, "goal3")
	fmt.Println(goals)
	productsArr := []Product{}
	productsArr = append(productsArr, Product{
		id:    1,
		title: "Pharma Drugs",
		price: 9.59,
	})
	productsArr = append(productsArr, Product{
		id:    2,
		title: "Dog Food",
		price: 12.00,
	})
	fmt.Println(productsArr)

	//creating a map

	courseRatings := make(map[string]float64)
	courseRatings["react"] = 3.4
	courseRatings["go"] = 3.1
	courseRatings["javascript"] = 4.9
	for key, values := range courseRatings {
		fmt.Println("key ,values", key, values)

	}
	//Anonymous functions
	ans := func(val int) int {
		return val * 4
	}(2)
	fmt.Println(ans)
	numbersArr := []int{3, 2, 1, 3}
	transformedFunction := checkArryType(numbersArr)
	fmt.Println(transformArr2(&numbersArr, transformedFunction))
	fmt.Println(transformArr2(&numbersArr, transformedFunction))
	transformArr2(&numbersArr, func(val int) int {
		return val * 4
	})

	numbersArr = []int{2, 2, 1, 3}
	functionToRun := checkArryType(numbersArr)
	fmt.Println(transformArray(numbersArr, functionToRun))
	fmt.Println(transformArray(numbersArr, func(value int) int {
		return value * 10
	}))
	//closure
	result := counter()
	result("12", 13, 14)
	result("13", 234, 234, 2342)

}
