package main

import "fmt"

func main() {
	// 1- if statement
	// excute a block of code if a condition is true
	/* Age := 18
	if Age >= 18 {
		fmt.Println("You are eligible to vote!")
	//2-else
	} else {
		fmt.Println("You are not eligible to vote.")
	}
	*/
	// 3- nasted if else statement
	var grades int
	fmt.Print("Enter your grades: ")
	// Read once; a second scan waits for another grade and may return EOF.
	_, err := fmt.Scan(&grades)
	if err != nil {
		fmt.Println("Error reading input:", err)
		return
	}

	// Keep else attached to its if; an extra closing brace before else is a syntax error.
	if grades >= 90 {
		fmt.Println("You got an A!")
	} else if grades >= 70 {
		if grades >= 80 {
			fmt.Println("You got a B+!")
		} else {
			fmt.Println("You got a B!")
		}
	} else {
		fmt.Println("You got a C!")
	}
}
