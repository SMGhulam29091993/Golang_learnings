package main

import "fmt"

func main(){

	//by default the values of array are initialized to zero for int
	// var arr [4]int
	// var arr [4]int = [4]int{1, 2, 3, 4}
	// var arr = [4]int{1, 2, 3, 4}
	// var arr = [...]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	// var arr [4]string
	// var arr [5]bool

	//adding values to array
	// arr[0] = 10
	// arr[9] = 11
	// fmt.Println(len(arr))
	// fmt.Println(arr)

	//2D array
	two_d_arrays_nums := [2][3]int{{1,2},{3,4}}

	fmt.Println(two_d_arrays_nums)
	fmt.Println(len(two_d_arrays_nums))
}