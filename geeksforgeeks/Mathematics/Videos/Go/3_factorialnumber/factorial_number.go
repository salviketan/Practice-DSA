package main

import (
	"errors"
	"fmt"
)

func factorialFor(numb *int) (int, error) {
	if *numb < 0 {
		return -1, errors.New("Can't work with negative number.")
	}

	factorialResult := 1
	if *numb == 0 {
		return factorialResult, nil
	}
	for i := 1; i <= *numb; i++ {
		factorialResult *= i
	}

	return factorialResult, nil

}

func factorialRecursion(numb *int) (int, error) {
	if *numb < 0 {
		return -1, errors.New("Can't process negative number.")
	}

	if *numb == 0 || *numb == 1 {
		return 1, nil
	}
	next := *numb - 1
	res, _ := factorialRecursion(&next)

	// fmt.Printf("*numb, res, next = %d, %d, %v\n", *numb, res, next)

	return *numb * res, nil

}

// func factorialRecursion(numb int) int {
// 	if numb < 0 {
// 		return -1
// 	}

// 	if numb == 0 || numb == 1 {
// 		return 1
// 	}

// 	return factorialRecursion(numb-1) * numb

// }

func main() {
	var inputNum int
	fmt.Printf("Enter number: ")
	fmt.Scanln(&inputNum)

	// result, err := factorialFor(&inputNum)
	result, err := factorialRecursion(&inputNum)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Printf("Factorial of %d! = %d\n", inputNum, result)
	}

	// result := factorialRecursion(inputNum)
	// fmt.Printf("Factorial of %d! = %d\n", inputNum, result)
}
