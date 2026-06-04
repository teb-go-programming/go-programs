package main

import (
	"fmt"

	"github.com/teb-go-programming/go-programs/exception"
)

func factorial(n int) (int, error) {

	if n < 0 {
		return 0, exception.ErrNegativeNumber
	}

	result := 1
	for i := 2; i <= n; i++ {
		result *= i
	}

	return result, nil
}

func main() {

	var n int

	fmt.Print("Enter number: ")
	fmt.Scanln(&n)

	res, err := factorial(n)

	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(res)
}
