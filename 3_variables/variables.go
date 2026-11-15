package main

import "fmt"


func main() {
	//var name string = "golang"

	//it infers its type if value is assigned
	var name = "golang"

	
	//short hand declaration
	//name := "golang"
	
	// var age int = 10
	// var age = 10
	age := 10

	// var isCool bool = true
	// var isCool = true
	isCool := true

	// var size float32 = 1.3
	// var size = 1.3
	size := 1.3
	
	
	fmt.Println("Hello World from", name)
	fmt.Println("And i am", age, "years old")
	fmt.Println("And I am cool?", isCool)
	fmt.Println("And my size is", size)
}