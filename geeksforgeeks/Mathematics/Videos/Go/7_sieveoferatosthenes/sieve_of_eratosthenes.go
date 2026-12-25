package main

import (
	"fmt"
	"primenumber"
)

func sieveOfEratosthenes(numb int) {
	if numb <= 1 {
		return
	}
	fmt.Printf("result 1: ")
	for i := 2; i <= numb; i++ {
		if primenumber.IsPrime2(i) {
			fmt.Printf("%d ", i)
		}
	}
	fmt.Println()
}

func sieveOfEratosthenes2(numb int) {
	var isComposite = make([]bool, numb+1)
	for i := 2; i*i <= numb; i++ {
		if !isComposite[i] {
			for j := i * i; j <= numb; j = j + i {
				isComposite[j] = true
			}
		}
	}
	fmt.Printf("result 2: ")
	for i := 2; i <= numb; i++ {
		if !isComposite[i] {
			fmt.Printf("%d ", i)
		}
	}
	fmt.Println()
}

func sieveOfEratosthenes3(numb int) {
	var isComposite = make([]bool, numb+1)
	fmt.Printf("result 3: ")
	for i := 2; i*i <= numb; i++ {
		if !isComposite[i] {
			fmt.Printf("%v ", i)
			for j := i * i; j <= numb; j = j + i {
				isComposite[j] = true
			}
		}
	}
	fmt.Println(isComposite)
	// for i := 2; i <= (len(isComposite) - 1); i++ {
	// 	if !isComposite[i] {
	// 		fmt.Printf("%d ", i)
	// 	}
	// }
	fmt.Println()
}

func main() {
	var num int
	fmt.Printf("Enter number: ")
	fmt.Scanln(&num)

	sieveOfEratosthenes(num)
	sieveOfEratosthenes2(num)
	sieveOfEratosthenes3(num)
}
