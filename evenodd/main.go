package main

import "fmt"

func main() {

	var n int

	fmt.Print("Enter number: ")
	fmt.Scanln(&n)

	if n == 0 {
		fmt.Println("Zero is neither odd nor even")
		return
	}

	if n%2 == 0 {
		fmt.Println("Even")
	} else {
		fmt.Println("Odd")
	}
}
