package main

import "fmt"

func main() {
	//slice is a dynamically sized array. It automatically grows
	// once append adds elemeents more then the capacity of the slice. 
	// It is a reference type and points to an underlying array.
	//It doubles the capacity of the slice when it grows.
	// var num []int
	// var num = make([]int,0,5)
	// num := []int{}

	// num = append(num,1)
	// num = append(num,2)
	// num = append(num,3)
	// num = append(num,4)
	// //cap (capacity) is the maximum number of elements that can be stored in a slice
	// fmt.Println(num)
	// fmt.Println(len(num))
	// fmt.Println(cap(num))
	// fmt.Println(num == nil)
	// fmt.Println(num[0])

	//Copy Function in golang
	// var nums = make([]int, 0, 5)
	// nums = append(nums,1)

	// var nums2 = make([]int, len(nums), cap(nums))

	// copy(nums2, nums)

	// fmt.Println(nums, nums2)

	// var nums = []int{1,2,3,4,5}

	// nums2 := nums[1:4] //slicing the array from index 1 to 3 (excluding 3)

	// fmt.Println(nums2)

	//slice package
	// nums1 := []int{1,2,3,4,5}
	// // nums3 := []int{6,7,8,9,10}
	// nums3 := []int{1,2,3,4,5}

	// fmt.Println(slices.Equal(nums1,nums3))

	//2-D slice
	nums := [][]int{{1,2,3},{4,5,6},{7,8,9}}
	fmt.Println(nums)

}