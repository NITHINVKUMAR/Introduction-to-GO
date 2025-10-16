// Package declaration it means this file belongs to the main package
package main

//Importing the fmt package for formatted I/O
import "fmt"

func main() {
	// var productName string = "Iphone"
	// fmt.Println("Product Name:", productName)
	// var productPrice int
	// fmt.Println("Product Price:", productPrice) // Default value of int is 0
	// //default value of string is ""
	// //default value of bool is false
	// //default value of float is 0.0
	// var ProductName2 = "Iphone2"
	// fmt.Println("Product Name 2:", ProductName2) //Even if we do not specify the type, it will be inferred automtically from the value
	// // var productName3
	// //fmt.Println("Product Name 3:", productName3) // This will throw an error as the variable is declared but not initialized
	// category := "Electronics" //Short hand declaration
	// fmt.Println("Category:", category)
	// productName = "Samsung" //Re-assigning the value to the variable
	// fmt.Println("Updated Product Name:", productName)
	// const stock = 100 //Constant variable, value cannot be changed
	// fmt.Println("Stock:", stock)

	// loops_demo()
	arrays_demo()
	maps_demo()

	x, y := check_odd_even(5)
	fmt.Println(x, y)
	pointers_demo()
}

func loops_demo() {
	for i := 0; i < 5; i++ {
		fmt.Println("Loop iteration:", i)
	}
	for i := range 3 {
		fmt.Println("Range loop iteration", i)
	}
	for i, char := range "Nithin" {
		fmt.Println("String range loop iteration", i, char)
	}
	// While loop in Go is implemented using for loop
	j := 0
	for j < 5 {
		fmt.Println("While loop iteration:", j)
		j++
	}
	for i := 0; i < 10; i++ {
		if i == 1 {
			continue
		}
		if i == 5 {
			break
		} else if i == 3 {
			continue
		} else {
			continue
		}
	}
}
func arrays_demo() {
	var arr1 [5]int //Array of integers with size 5
	arr1[0] = 1
	arr1[1] = 2
	arr1[2] = 3
	arr1[3] = 4
	arr1[4] = 5

	//Dynamic array also known as slice
	var arr2 []int
	arr2 = append(arr2, 1, 2, 3, 4, 5, 6) //append only works with slices
	fmt.Println(arr2)
	arr3 := []int{10, 20, 30, 40, 50}
	fmt.Println(arr3)
	for key, value := range arr3 {
		fmt.Println("Key:", key, "Value:", value)
	}
}
func maps_demo() {
	var productMap = map[string]int{
		"Iphone":  999,
		"Samsung": 899,
		"OnePlus": 799,
	}
	customMap := map[string]string{}
	customMap["name"] = "Nithin"

	emptyMap := make(map[string]int)
	emptyMap["key1"] = 1
	emptyMap["key2"] = 2
	fmt.Println(productMap)
	fmt.Println(customMap)
	fmt.Println(emptyMap)
}
func check_odd_even(num int) (string, int) {
	if num%2 == 0 {
		return "Even", 0
	} else {
		return "Odd", 1
	}
}
func pointers_demo() {
	a := 10
	var ptr *int = &a //Pointer to a
	fmt.Println("Value of a:", a)
	fmt.Println("Address of a:", &a)
	fmt.Println("Value of ptr (address of a):", ptr)
	fmt.Println("Value at address ptr:", *ptr)

}

// To run this code, use the command: go run class1.go
// To build an executable or compile, use the command: go build class1.go
