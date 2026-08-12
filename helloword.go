package main

import "fmt"

func main() {
	var name string = "Golang"
	var age int = 10

	// 1. Sử dụng %T để xem kiểu dữ liệu
	fmt.Printf("%T\n", name) // Kết quả: string
	fmt.Printf("%T\n", age)  // Kết quả: int

	// 2. Sử dụng %s để in giá trị
	fmt.Printf("Ngôn ngữ: %s\n", name) // Kết quả: Ngôn ngữ: Golang

	// 3. Trường hợp truyền sai kiểu cho %s
	fmt.Printf("Tuổi: %s\n", age) // Kết quả: Tuổi: %!s(int=10) -> Báo lỗi do age là int, không phải string
}
