package main

import "fmt"

// Naive way
func divisiorsOfNumber(numb int) []int {
	var result []int
	if numb <= 0 {
		result = append(result, -1)
		return result
	}
	for i := 1; i <= numb/2; i++ {
		if numb%i == 0 {
			result = append(result, i)
		}
	}
	result = append(result, numb)

	return result
}

// Efficient Approach
func divisiorsOfNumber2(numb int) []int {
	var result []int
	if numb <= 0 {
		result = append(result, -1)
		return result
	}
	for i := 1; i*i <= numb; i++ {
		if numb%i == 0 {
			result = append(result, i)
			if i != numb/i {
				result = append(result, numb/i)
			}
		}
	}

	return result
}

// More Efficient Approach
func divisiorsOfNumber3(numb int) []int {
	var result []int
	if numb <= 0 {
		result = append(result, -1)
		return result
	}
	i := 1
	for i*i <= numb {
		if numb%i == 0 {
			result = append(result, i)
		}
		i += 1
	}
	for i >= 1 {
		if numb%i == 0 && !(i >= numb/i) {
			result = append(result, numb/i)
		}
		i--
	}

	return result
}

func main() {
	var num int
	fmt.Printf("Enter number: ")
	fmt.Scanln(&num)

	listOfDivisiors3 := divisiorsOfNumber3(num)
	fmt.Println("result 3: ", listOfDivisiors3)

	listOfDivisiors2 := divisiorsOfNumber2(num)
	fmt.Println("result 2: ", listOfDivisiors2)

	listOfDivisiors := divisiorsOfNumber(num)
	fmt.Println("result 1: ", listOfDivisiors)

}
