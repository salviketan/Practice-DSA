package main

import (
	"fmt"
	"primenumber"
)

// Naive way
func primeFactors(numb int) {
	if numb <= 1 {
		return
	}
	for i := 2; i <= numb; i++ {
		if primenumber.IsPrime2(i) {
			x := i
			for numb%x == 0 {
				fmt.Printf("result 1: %d\n", i)
				x = x * i
			}
		}
	}
}

// Efficient Approach
func primeFactors2(numb int) {
	temp := numb
	if numb <= 1 {
		return
	}
	for i := 2; i*i <= numb; i++ {
		if primenumber.IsPrime2(i) {
			x := i
			for temp%x == 0 {
				fmt.Printf("result 2: %d\n", i)
				temp = temp / x
			}
		}
	}
	if temp > 1 {
		fmt.Printf("result 2: %d\n", temp)
	}
}

// More Efficient Approach
func primeFactors3(numb int) {
	if numb <= 1 {
		return
	}
	temp := numb
	for temp%2 == 0 {
		fmt.Printf("result 3: %d\n", 2)
		temp = temp / 2
	}
	for temp%3 == 0 {
		fmt.Printf("result 3: %d\n", 3)
		temp = temp / 3
	}
	for i := 5; i*i <= temp; i += 6 {
		for temp%i == 0 {
			fmt.Printf("result 3: %d\n", i)
			temp = temp / i
		}
		for temp%(i+2) == 0 {
			fmt.Printf("result 3: %d\n", (i + 2))
			temp = temp / (i + 2)
		}
	}
	if temp > 3 {
		fmt.Printf("result 3: %d\n", temp)
	}

}

func main() {
	var num int
	fmt.Printf("Enter number: ")
	fmt.Scanln(&num)

	primeFactors(num)
	fmt.Println()
	primeFactors2(num)
	fmt.Println()
	primeFactors3(num)
}
