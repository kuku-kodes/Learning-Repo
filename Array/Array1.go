/*Problem: Write a Go program that takes an array of 6 integers
 and counts how many numbers inside the array are even and how many are odd*/

package main 
import "fmt"

func main() {
	var arr1 = [6]int{3,4,5,6,7,8}
	var countEven, countOdd int = 0,0

	for i:=0 ; i<len(arr1); i++ {
		if arr1[i] % 2 == 0 {
			countEven++
		}else {
			countOdd++
		}
		}

	fmt.Println("Count of even numbers: ", countEven)
	fmt.Println("Count of odd numbers: ", countOdd)
}

