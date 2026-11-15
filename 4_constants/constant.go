package main

import "fmt"


const age int = 33
var isCool bool = true

//but short hand declaration cannot be used outside functions size := 1.3

func main(){
	const name string = "golang"

	//constant grouping
	const (
		port = 8080
		host = "localhost"
	)

	// name := "raj" //same name cannot be used for both constant and variable 
	fmt.Println("Hello World from", name)
	fmt.Println("And my age is :", age)
	fmt.Println("And I am cool?", isCool)
	fmt.Println("And my port is", port, "and host is", host)
}