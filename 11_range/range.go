package main

import (
	"fmt"
)

func main() {
	nums := []int{6,8,9,3,4,5,7,1,2}
	
	sums := 0

	for index, num := range nums {
		sums += num
		fmt.Println("Index:", index, "Num:", num, "Sums:", sums)
	}

	fmt.Println("Total Sums:", sums)

	//iterating over object/maps
	object := map[string]string{"fname": "John", "lname": "Doe"}

	for key,value := range object {
		fmt.Println("key :", key,"\nvalue :", value)
	}

	//iterating over string
	for index, char := range "golang" {
		//if not enclosed in string() it will print the 
		// ascii value of the char or unicode value of the char
		//starting bvte of rune is 0 and ending byte of rune is 1
		// if the code is less than 255 -> it will take 
		// less than 1 byte and print the ascii value of the char
		// if the code is greater than 255 -> it will take 
		// more than 1 byte and print the unicode value of the char
		fmt.Printf("%T", string(char))
		fmt.Println("Index:", index, "Char:", string(char))
	}
}