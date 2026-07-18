// Problem: Write a Go program that loops through an integer array to scan, compare, and output 
// the smallest (minimum) value hidden inside the list.
package main 
import "fmt"

func main() {
	var arr1 = [5]int{45, 12, 89, 7, 34}
	var smallest int = arr1[0]

	for i:=0 ; i<5; i++ {
		if(arr1[i]<smallest) {
           smallest = arr1[i]
		}
	}
	fmt.Println("the smallest number is: ", smallest)

}