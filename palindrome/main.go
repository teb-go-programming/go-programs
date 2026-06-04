package main

import (
	"fmt"

	"github.com/teb-go-programming/go-programs/exception"
)

func checkPalindromeNumber(input int64) (bool, error) {

	if input < 0 {
		return false, exception.ErrNegativeNumber
	}

	temp := input
	var result int64

	for temp != 0 {
		result = result*10 + temp%10
		temp /= 10
	}

	return input == result, nil
}

func main() {

	var input int64

	fmt.Print("Enter number: ")
	fmt.Scanln(&input)

	result, err := checkPalindromeNumber(input)

	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(result)
}
