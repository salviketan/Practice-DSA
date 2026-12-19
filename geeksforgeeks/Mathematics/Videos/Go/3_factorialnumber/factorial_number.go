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

// func factorialRecursion()  {

// }

func main() {
	var inputNum int
	fmt.Printf("Enter number: ")
	fmt.Scanln(&inputNum)

	result, err := factorialFor(&inputNum)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Printf("Factorial of %d! = %d\n", inputNum, result)
	}
}
