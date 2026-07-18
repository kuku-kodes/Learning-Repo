// Problem: Write a Go program that takes an array of integers
// and prints its elements in completely reverse order (from the last index down to index 0).

package main 

import "fmt"

func main () {
	
	var size int = 0
	var arr1 []int
	 
	fmt.Println("Enter the size of the array: ")
	fmt.Scan(&size)

	arr1 = make([]int, size)

	fmt.Println("enter the elements of the array:")
	for i:=0; i<size; i++ {
		fmt.Printf("enter element %d: ", i)
		fmt.Scan(&arr1[i])	
	}

	for i:=len(arr1)-1; i>=0; i-- {
		fmt.Printf(" %d", arr1[i])
	}

}
