package functions

import (
	"errors"
	"fmt"
)

func Test() {
	// add(5, 6)
	// fmt.Println(subtract(5, 6))

	// diff := subtract(5, 6)
	// fmt.Println("Diff: ", diff)

	// introduce("Ejay", 23, true)

	// resultD, err := divide(25, 0)
	// if err != nil {
	// 	fmt.Println("Error: ", err)
	// }

	// fmt.Println("Result: ", resultD)

	// resultM := mult(10, 10)
	// resultMod := mod(7, 3)

	// fmt.Println("Divide Result: ", resultD)
	// fmt.Println("Multiplication Result: ", resultM)
	// fmt.Println("Modulo Result: ", resultMod)

	// message, isAllowed := checkAge(18)
	// fmt.Println("Message: ", message)
	// fmt.Println("Allowed: ", isAllowed)

	// variadicFunc(10, 10, 10, 10, 10)

	// countdownNumber(5)

	factorial(5)

}

// func add(a int, b int) {
// 	fmt.Println(a + b)
// }

func add(a, b int) {
	fmt.Println(a + b)
}

func subtract(a, b int) int {
	return a - b
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by zero")
	}

	return a / b, nil
}

func mult(a, b int) int {
	return a * b
}

func mod(a int, b int) int {
	return a % b
}

func introduce(name string, age int, isEnrolled bool) {
	fmt.Println("Name: ", name)
	fmt.Println("Age: ", age)
	result := " "
	if isEnrolled {
		result = "Yes"
	} else {
		result = "no"
	}
	fmt.Println("Enrolled: ", result)
}

func checkAge(age int) (message string, isAllowed bool) {
	if age >= 18 {
		message = "Your age is eligible"
		isAllowed = true
	} else {
		message = "Your age is not eligible"
		isAllowed = false
	}
	return
}

func variadicFunc(numbers ...int) {
	total := 0

	for _, number := range numbers {
		total += number
	}

	fmt.Println("Total: ", total)
}

func countdownNumber(number int) {
	if number == 0 {
		return
	}

	fmt.Println(number)

	countdownNumber(number - 1)
}

func factorial(number int) {
	if number == 0 {
		return
	}

	fmt.Println(number)

	factorial(number - 1)
}
