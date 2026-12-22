package primenumber

// import "fmt"

func isPrime(num int) bool {
	if num <= 1 {
		return false
	}
	i := 2
	for i*i <= num {
		if num%i == 0 {
			return false
		}
		i++
	}
	return true
}

func IsPrime2(num int) bool {
	if num <= 1 {
		return false
	}
	if num == 2 || num == 3 {
		return true
	}
	if num%2 == 0 || num%3 == 0 {
		return false
	}
	for i := 5; (i * i) <= num; i += 6 {
		if num%i == 0&num%(i+2) {
			return false
		}
	}
	return true
}

// func main() {
// 	var numb int
// 	fmt.Printf("Enter number: ")
// 	fmt.Scanln(&numb)

// 	result := isPrime(numb)
// 	if result {
// 		fmt.Println("Number is prime.")
// 	} else {
// 		fmt.Println("Number is not prime.")
// 	}

// 	result2 := isPrime2(numb)
// 	if result2 {
// 		fmt.Println("Number is prime.")
// 	} else {
// 		fmt.Println("Number is not prime.")
// 	}

// }
