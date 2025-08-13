package main

type transformfn func(int) int

func transformArr1(numbers *[]int) []int {
	doubleArr := make([]int, 0)
	for _, value := range *numbers {
		doubleArr = append(doubleArr, value*2)
	}
	return doubleArr
}

func transformArr2(numbers *[]int, transformFun transformfn) []int {
	transformedArr := make([]int, 0)
	for _, value := range *numbers {
		transformedArr = append(transformedArr, transformFun(value))
	}
	return transformedArr
}

func checkArryType(numbers *[]int) transformfn {
	dnumbers := *numbers
	if dnumbers[0]%2 == 0 {
		return double
	}
	return triple
}
func closure(numbers *[]int, factor int) []int {
	mutipliedarr := transformArr2(numbers, func(v int) int {
		return v * factor
	})
	return mutipliedarr
}
func double(val int) int {
	return val * 2
}
func triple(val int) int {
	return val * 3
}
