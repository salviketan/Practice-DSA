package countdigits

func CountDigits(numb int) int {
	var numLen int

	if numb == 0 {
		numLen = 1
	}
	for numb > 0 {
		numLen += 1
		numb = numb / 10
	}
	return numLen
}

// func main() {
// 	var inputNum int
// 	fmt.Printf("Enter number: ")
// 	fmt.Scanln(&inputNum)
// 	fmt.Printf("inputNum : %d\n", inputNum)
// 	num := inputNum

// 	print("\n")
// 	// Find length using loop method (no conversion needed)
// 	if inputNum < 0 {
// 		fmt.Println("Number can't be less than zero")
// 	} else {
// 		numLen := CountDigits(num)
// 		fmt.Printf("lenght of num using loop: %d\n", numLen)

// 		print("\n")
// 		// Find length using string conversion
// 		numStr := strconv.Itoa(inputNum)
// 		fmt.Printf("lenght of num using string conversion: %d\n", len(numStr))
// 	}
// }
