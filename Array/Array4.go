// Problem: Create an array that holds 4 floating-point numbers (float64). Calculate the total 
// sum of these numbers first, and then calculate and print their average value.
package main 
import "fmt"

func main() {
	var arr = [5]float64{85.5, 90.0, 78.5, 92.0, 88.4}
    var totalSum, totalAvg float64 = 0.0, 0.0

	for i:=0; i<len(arr); i++ {
		totalSum = totalSum + arr[i]
         totalAvg = totalSum/ 5

	}
    fmt.Println("total sum : ", totalSum)
	fmt.Println("total average : ", totalAvg)
}