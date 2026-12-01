package main

import "fmt"

func main() {

	//  arithmetic operators
	//	A := 10
	//	B := 20
	//C := 11
	//D := 3

	/*
		fmt.Println("A + B =", A+B) // addition 30
		fmt.Println("A - B =", A-B) // subtraction -10
		fmt.Println("A * B =", A*B) // multiplication 200
		fmt.Println("A / B =", A/B) // division 0
		fmt.Println("C % D =", C%D) // modulus 2
		A++
		fmt.Println("A++ =", A) // increment 11
		A--
		fmt.Println("A-- = ", A) // descrement 10
	*/
	/*
		//  relational operators
		// Equal to
		fmt.Println("A == B =", A == B) // Equals - false
		// Not equal to
		fmt.Println("A != B =", A != B) // Equals - true
		// Greater than
		fmt.Println("A > B =", A > B) // Equals - false
		// Less than
		fmt.Println("A < B =", A < B) // Equals - true
		// Greater than or equal to
		fmt.Println("A >= B =", A >= B) // Equals - false
		// Less than or equal to
		fmt.Println("A <= B =", A <= B) // Equals - true
	*/
	/*A := true
	B := false

	// logical operators
	// AND operator
	fmt.Println("A && B =", A && B) // false
	// OR operator
	fmt.Println("A || B =", A || B) // true
	// NOT operator
	fmt.Println("!A =", !A) // false
	fmt.Println("!B =", !B) // true
	*/

	/*A := 10
	B := 20

	A += B                     // A = A + B
	fmt.Println("A += B =", A) // 30
	A -= B                     // A = A - B
	fmt.Println("A -= B =", A) // 10
	*/

	// bitwise operators
	A := 30
	// 11110

	// bitwise AND assignment operator
	A &= 2
	fmt.Println("A & B =", A) // 0 AND
	// bitwise OR assignment operator
	A |= 2
	fmt.Println("A | B =", A) // 30 OR
	// bitwise XOR assignment operator
	A ^= 2
	fmt.Println("A ^ B =", A) // 30 XOR
	// bitwise AND NOT assignment operator
	A &^= 2
	fmt.Println("A &^ B =", A) // 10 AND NOT

	fmt.Println("A << 2 =", A<<2) // 40 left shift
	fmt.Println("A >> 2 =", A>>2) // 2 right shift
	fmt.Println("~A = 3 =", ^A)   // -1 one's complement

}
