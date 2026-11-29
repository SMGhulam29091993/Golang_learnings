package main

import (
	"fmt"
	"maps"
)

//maps -> hash, object, dictionary
func main() {
	//creating a map
	//m := make(map[keytype]valuetype)

	// m := make(map[string]int)

	// m["a"] = 1
	// m["b"] = 2
	// m["c"] = 3

	m := map[string]int{"a": 1, "b": 2, "c": 3}

	//printing the map
	fmt.Println(m["b"])
	//if the key is not present in the map, it returns the zero value of the value 
	// type
	fmt.Println(m["d"])

	fmt.Println(len(m))

	//deleting a key from the map
	delete(m, "b")
	fmt.Println(m)

	//clearing a map
	//  clear(m)
	// fmt.Println(m)

	//checking if a key is present in the map
	not_ok, ok := m["a"]
	//not_ok : this returns the value of the key if it is present in the map
	fmt.Println(not_ok)
	fmt.Println(ok)

	_, ok = m["b"]
	fmt.Println(ok)

	//comparing two maps
	m1 := map[string]int{"prices": 100, "phones": 4}
	m2 := map[string]int{"prices": 100, "phones": 4}

	fmt.Println(maps.Equal(m1,m2))
}