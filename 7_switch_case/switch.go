package main

import "fmt"


func main() {
	// i := 9
	//simple switch case
	// switch i {
	// case 1 :
	// 	fmt.Println("i is 1")
	// case 2 :
	// 	fmt.Println("i is 2")
	// case 3 :
	// 	fmt.Println("i is 3")
	// case 4 :
	// 	fmt.Println("i is 4")
	// case 5 :
	// 	fmt.Println("i is 5")
	// default :
	// 	fmt.Println("i is not between 1 and 5")
	// }

	//multiple case values
	// switch time.Now().Weekday() {
	// 	case time.Saturday, time.Sunday:
	// 		println("It's the weekend")
	// 	default:
	// 		println("It's a workday")
	// }

	//type switch
	
	whoAmI := func(i interface{}) {
		switch t := i.(type){
		case int:
			fmt.Println("I am an integer")
		case string:
			fmt.Println("I am a string")
		case bool:
			fmt.Println("I am a boolean")
		default:
			fmt.Printf("I don't know type. It maybe %T\n", t)
		}
	}

	whoAmI(998.097)
}