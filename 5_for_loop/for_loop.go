package main

import "fmt"

//for loop is the only construct in golang that can be used
// to iterate over a collection of data
func main() {
	//using  for loop as while loop
	// i := 1
	// for i<= 3 {
	// 	fmt.Println("Hello World from", i)
	// 	i++
	// }

	//infinite loop
	//for {
	//	fmt.Println("Hello World")
	//}

	//classic for loop
	// for j := 0; j <= 3; j++ {
	// 	if j == 0 {
	// 		continue
	// 	}
	// 	fmt.Println("Hello World from", j)
	// }

	// range in golang simialr to python python range function
	for k:= range 3 {
		fmt.Println("Hello World from", k)
	}
}