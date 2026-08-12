package main

import "fmt"

func main() {
	arr := [...]int{1, 2, 3, 4, 5}
	slice := arr[1:4] // [2, 3, 4]
	for i, _ := range slice {
		slice[i]++
	}
	fmt.Println(slice) // [3, 4, 5]
	fmt.Println(arr)   // [1, 3, 4, 5, 5]
}
