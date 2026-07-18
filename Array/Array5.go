// Problem: Write a program that takes an array of 5 strings (like product names) and checks 
// if a specific target string appears more than once (is a duplicate) inside that list.

package main
import "fmt"

func main() {
	var arr1 = [5]string{"apple","cherry", "date", "banana", "banana"}
    var count int = 0

	for i:=0; i<5; i++ {

		for j:= 0; j<5;j++{

			if (arr1[i] == arr1[j]){
			count = count +1
		}
	}
	if(count==2){
			fmt.Println("element", arr1[i], "is repeated more then once")
			break
		}else{
			count = 0
		}

	}

}