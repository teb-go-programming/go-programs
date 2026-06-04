package main

import (
	"fmt"

	"github.com/teb-go-programming/go-programs/exception"
)

func fibonacci(limit int) (int, error) {

	if limit < 0 {
		return 0, exception.ErrNegativeNumber
	}

	if limit == 0 {
		return 0, nil
	}

	if limit == 1 {
		return 1, nil
	}

	result := 0
	temp := 0
	next := 1

	for limit >= 0 {
		next += result
		result = temp
		temp = next
		limit--
	}

	return result, nil
}

func main() {

	var limit int

	fmt.Print("Enter limit: ")
	fmt.Scanln(&limit)

	result, err := fibonacci(limit)

	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(result)
}
