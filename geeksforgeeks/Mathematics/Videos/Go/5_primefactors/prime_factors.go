package main

import (
	"fmt"
	"primenumber"
)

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

func main() {
	var num int
	fmt.Printf("Enter number: ")
	fmt.Scanln(&num)

	primeFactors(num)
	primeFactors2(num)
}
