package main

import "fmt"

func findEvenOdd(n int) (string, error) {

	if n == 0 {
		return "", fmt.Errorf("zero is neither odd nor even")
	}

	if n%2 == 0 {
		return "Even", nil
	}

	return "Odd", nil
}

func main() {

	var n int

	fmt.Print("Enter number: ")
	fmt.Scanln(&n)

	result, err := findEvenOdd(n)

	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(result)
}
