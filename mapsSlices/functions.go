package main

import "fmt"

type transformfn func(int) int

func transformArr2(numbers *[]int, transformFun transformfn) []int {
	transformedArr := make([]int, 0)
	for _, value := range *numbers {
		transformedArr = append(transformedArr, transformFun(value))
	}
	return transformedArr
}

func double(val int) int {
	return val * 2
}
func triple(val int) int {
	return val * 3
}
func transformArray(nums []int, transform transformfn) []int {
	result := make([]int, 0)
	for _, value := range nums {
		result = append(result, transform(value))
	}
	return result
}
func checkArryType(nums []int) transformfn {
	if nums[0]%2 == 0 {
		return double
	}
	return triple
}
func counter() func(string, ...int) {
	value := 1
	return func(username string, numbers ...int) {
		fmt.Println(numbers)
		fmt.Println(value)
	}
}
