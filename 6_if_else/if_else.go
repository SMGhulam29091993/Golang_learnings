package main

import "fmt"

func main() {
	// age := 16

	// if age >= 18 {
	// 	fmt.Println("You are an adult")
	// }else if age >= 13 {
	// 	fmt.Println("You are a teenager")
	// }else {
	// 	fmt.Println("You are a minor")
	// }

	admin := "Admin"
	hasPermission := false

	if admin == "Admin" && hasPermission {
		fmt.Println("You are an admin and have permission")
	}else if admin == "Admin" && !hasPermission {
		fmt.Println("You are an admin but don't have permission")
	}else {
		fmt.Println("You are not an admin")
	}
}