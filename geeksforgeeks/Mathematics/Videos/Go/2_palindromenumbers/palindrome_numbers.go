package main

import (
	"countdigits"
	"fmt"
)

func isPalindrome(number *int) {
	loopCount := countdigits.CountDigits(*number)
	loop := loopCount / 2
	inputNum := loopCount%2 != 0

	var rev int
	for range loop {
		rev = (rev * 10) + *number%10
		*number = *number / 10
	}
	if inputNum {
		*number /= 10
	}

	// fmt.Println("num", num, "rev", rev)
	if *number == rev {
		fmt.Println("Number is palindrome.")
	} else {
		fmt.Println("Number is not palindrome.")
	}
}

func main() {
	var num int
	fmt.Println("Enter a number: ")
	fmt.Scanln(&num)

	isPalindrome(&num)
}
