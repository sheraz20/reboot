/*
================================================================================
GO (GOLANG) STUDY NOTES & RUNNABLE REFERENCE (CHAPTERS 0 – 7)
Course: Golang Programming Full Course (BekBrace)
================================================================================

CHAPTER 0 & 1: INTRODUCTION & SETUP
--------------------------------------------------------------------------------
Key Characteristics of Go:
  - Statically Typed: Data types are checked at compile time (catches bugs early).
  - Compiled: Compiles directly to fast machine code (like C/C++).
  - Garbage Collected: Automatic memory management.
  - Simple & Minimalist: Clean syntax designed for readability.
  - Built-in Concurrency: Native support for goroutines and channels.

Essential CLI Commands to Remember:
  - go version              -> Verify Go installation and version.
  - go mod init <name>      -> Creates go.mod to track project dependencies.
  - go run main.go          -> Compiles and runs the file immediately.
  - go build -o main.exe    -> Compiles into a standalone executable file.
  - ./main.exe              -> Runs the compiled executable (Git Bash / terminal).

Environment Reminder:
  - Make sure GOPATH is set in your system Environment Variables.
================================================================================
*/

// ============================================================================
// CHAPTER 2: BASIC SYNTAX
// ============================================================================
// Rules to Remember:
//  1. Every Go file MUST start with a package declaration.
//     "package main" tells Go this is a standalone executable, not a library.
//  2. Go is STRICT about unused imports and unused local variables:
//     importing a package or declaring a variable without using it will cause
//     a compile-time error.
//  3. Exported functions from packages ALWAYS start with a CAPITAL letter
//     (e.g., fmt.Println, fmt.Printf).
//  4. Semicolons are optional; the Go compiler inserts them automatically.

package main

import "fmt"

// Single-line comments use double forward slashes (//).
/*
   Multi-line comments are wrapped between /* and */

// func main() is the required entry point where program execution begins.
func main() {
	fmt.Println("=== CHAPTER 2: BASIC SYNTAX ===")
	fmt.Println("Hello, World!")

	// ========================================================================
	// CHAPTER 3: PRIMITIVE DATA TYPES
	// ========================================================================
	// Rules to Remember:
	//  1. Signed integers (int, int8, int16, int32, int64) can be negative or positive.
	//  2. Unsigned integers (uint, uint8, uint16, uint32, uint64) MUST be 0 or positive.
	//  3. Default "int" and "uint" sizes depend on your OS (32-bit or 64-bit).
	//  4. Prefer float64 over float32 for better decimal precision.
	//  5. Booleans (bool) only hold true or false.
	//  6. Strings are always wrapped in double quotes ("...").

	fmt.Println("\n=== CHAPTER 3: PRIMITIVE DATA TYPES ===")

	// 1A. Signed Integers (positive or negative)
	var i int = -128
	var i8 int8 = 127                   // 8-bit: -128 to 127
	var i16 int16 = 32767               // 16-bit
	var i32 int32 = 2147483647          // 32-bit
	var i64 int64 = 9223372036854775807 // 64-bit
	fmt.Println("Signed Integers:", i, i8, i16, i32, i64)

	// 1B. Unsigned Integers (0 and positive only)
	var u uint = 128
	var u8 uint8 = 255
	var u16 uint16 = 65535
	var u32 uint32 = 4294967295
	var u64 uint64 = 18446744073709551615
	fmt.Println("Unsigned Integers:", u, u8, u16, u32, u64)

	// 2. Floating-Point Numbers (decimals)
	var lp float32 = 1.23456789012345 // Low precision (~7 digits)
	var hp float64 = 1.23456789012345 // High precision (~15-17 digits)
	fmt.Println("float32 (low precision):", lp)
	fmt.Println("float64 (high precision):", hp)

	// 3. Booleans
	var isActive bool = true
	var isOn bool = false
	fmt.Println("Booleans -> isActive:", isActive, "| isOn:", isOn)

	// 4. Complex Numbers (real + imaginary part)
	var cn1 complex128 = complex(5, 10) // 5 + 10i
	var cn2 complex64 = complex(2, 7)   // 2 + 7i
	fmt.Println("Complex -> cn1:", cn1, "| cn2:", cn2)

	// 5. Strings
	var name string = "Kermit the Frog"
	fmt.Println("My name is", name)

	// ========================================================================
	// CHAPTER 4: VARIABLES
	// ========================================================================
	// Rules to Remember:
	//  1. Three ways to declare variables:
	//       Way 1: Separate lines      -> var x int; x = 10
	//       Way 2: Same line (static)  -> var x int = 10
	//       Way 3: Shorthand (inferred)-> x := 10
	//  2. Shorthand ":=" ONLY works inside functions and ONLY for new variables.
	//  3. Type Lock: You can change a variable's VALUE, but NEVER its TYPE,
	//     and you cannot redeclare the same name in the same scope.
	//  4. Use fmt.Printf("%T\n", variable) to inspect the type Go inferred.

	fmt.Println("\n=== CHAPTER 4: VARIABLES ===")

	// Way 1: Declare first, assign later (Go linter prefers merging these when possible)
	var mango string
	mango = "This is a mango"
	mango = "This is a big mango" // Reassigning value is allowed
	fmt.Println(mango)

	// Way 2: Declare and assign on the same line (Static Type Declaration)
	var height int = 23
	var x float64 = 20.5
	fmt.Println("Height:", height)
	fmt.Printf("x is of type %T\n", x)

	// Way 3: Shorthand notation ":=" (Dynamic / Type Inference)
	age := 54
	city := "Washington"
	fmt.Println("Age:", age, "| City:", city)
	fmt.Printf("age is of type %T\n", age)

	// Multiple declaration of the SAME type on one line
	var apples, oranges int = 23, 78
	fruits := apples + oranges
	fmt.Println("Apples:", apples, "| Oranges:", oranges, "| Total:", fruits)

	// Mixed-type multiple declaration (Go infers each type independently)
	aMix, bMix, cMix := 758.52, 8, "foo bar"
	fmt.Printf("aMix: %T, bMix: %T, cMix: %T\n", aMix, bMix, cMix)

	// ========================================================================
	// CHAPTER 5: CONSTANTS
	// ========================================================================
	// Rules to Remember:
	//  1. Declared with "const"; values are immutable (cannot change at runtime).
	//  2. Best practice: name constants in UPPERCASE.
	//  3. Integer literal prefixes:
	//       No prefix -> Decimal (base 10)
	//       0         -> Octal   (base 8)
	//       0x        -> Hex     (base 16)
	//  4. Common string escape sequences:
	//       \n -> New line
	//       \" -> Literal double quote inside a string
	//  5. Constants can be used in compile-time math expressions.

	fmt.Println("\n=== CHAPTER 5: CONSTANTS ===")

	const USER_NAME string = "John Doe"
	const PRICE int = 100
	const PI float64 = 3.14159
	const AVOGADRO = 6.022e23 // Scientific notation float literal
	const ACTIVE bool = true
	fmt.Println("Const:", USER_NAME, "| Price:", PRICE, "| Pi:", PI, "| Avogadro:", AVOGADRO, "| Active:", ACTIVE)

	// Grouped constant block with number bases
	const (
		DECIMAL = 255  // Base 10
		OCTAL   = 0377 // Base 8  (equals 255)
		HEX     = 0xFF // Base 16 (equals 255)
	)
	fmt.Println("Bases -> Decimal:", DECIMAL, "| Octal:", OCTAL, "| Hex:", HEX)

	// Escape sequences & concatenation
	const QUOTE = "\"Go is simple\" - A Programmer\n"
	fmt.Print(QUOTE)

	const CONCAT = "Hello " + "from Go!"
	fmt.Println(CONCAT)

	// Compile-time calculation
	const LENGTH = 50
	const WIDTH = 5
	const AREA = LENGTH * WIDTH
	fmt.Println("Area:", AREA)

	// ========================================================================
	// CHAPTER 6: OPERATORS
	// ========================================================================
	// Rules to Remember:
	//  1. Integer Division Trap: int / int drops the decimal (10 / 20 == 0).
	//  2. Modulus (%): Returns the remainder (11 % 3 == 2). Great for even/odd checks.
	//  3. Increment (++) and Decrement (--) are standalone statements in Go.
	//  4. Relational operators (==, !=, >, <, >=, <=) always return a bool.
	//  5. Logical operators:
	//       && (AND) -> true ONLY if both sides are true
	//       || (OR)  -> true if at least one side is true
	//       !  (NOT) -> flips true to false and false to true
	//  6. Pointers preview:
	//       &var -> gets the memory address of a variable
	//       *ptr -> dereferences the pointer to read the value at that address

	fmt.Println("\n=== CHAPTER 6: OPERATORS ===")

	// 1. Arithmetic Operators
	a, b := 10, 20
	fmt.Println("a + b =", a+b)             // 30
	fmt.Println("a - b =", a-b)             // -10
	fmt.Println("a * b =", a*b)             // 200
	fmt.Println("a / b (int div) =", a/b)   // 0 (decimal is truncated)
	fmt.Println("11 % 3 (modulus) =", 11%3) // 2

	a++ // a becomes 11
	fmt.Println("After a++:", a)
	a-- // a returns to 10
	fmt.Println("After a--:", a)

	// 2. Relational (Comparison) Operators
	fmt.Println("a == b:", a == b) // false
	fmt.Println("a != b:", a != b) // true
	fmt.Println("a > b:", a > b)   // false
	fmt.Println("a < b:", a < b)   // true
	fmt.Println("a >= b:", a >= b) // false
	fmt.Println("a <= b:", a <= b) // true

	// 3. Logical Operators
	isRainy, isMuddy := true, false
	fmt.Println("AND (&&):", isRainy && isMuddy) // false
	fmt.Println("OR  (||):", isRainy || isMuddy) // true
	fmt.Println("NOT (!): ", !isRainy)           // false

	// 4. Assignment Operators
	a += b // a = a + b (10 + 20 = 30)
	fmt.Println("After a += b:", a)
	a -= b // a = a - b (30 - 20 = 10)
	fmt.Println("After a -= b:", a)

	// 5. Bitwise Operators (binary representation: 30 = 11110, 2 = 00010)
	c := 30
	fmt.Println("Bitwise AND (30 & 2):", c&2)   // 2
	fmt.Println("Bitwise OR  (30 | 2):", c|2)   // 30
	fmt.Println("Bitwise XOR (30 ^ 2):", c^2)   // 28
	fmt.Println("Bitwise NOT (^30):", ^c)       // -31
	fmt.Println("Left Shift  (30 << 1):", c<<1) // 60 (multiply by 2)
	fmt.Println("Right Shift (30 >> 1):", c>>1) // 15 (divide by 2)

	// 6. Miscellaneous Operators (Pointers)
	ptr := &a
	fmt.Println("Memory address of a (&a):", ptr)
	fmt.Println("Value at pointer (*ptr):", *ptr) // 10

	// ========================================================================
	// CHAPTER 7: CONTROL FLOW (IF-ELSE)
	// ========================================================================
	// Rules to Remember:
	//  1. Go does NOT require parentheses () around the condition.
	//  2. Formatting Rule: Opening '{' MUST be on the same line as if/else.
	//     "else" and "else if" MUST be on the same line as the previous '}'.
	//  3. Evaluation Order: Conditions are checked top-to-bottom; ONLY the
	//     first branch that evaluates to true will execute. Order thresholds
	//     cleanly (e.g., highest first: 90, then 80).
	//  4. Nested if-else Scope: An "else" always belongs to the nearest
	//     enclosing "if" inside the same { ... } block.

	fmt.Println("\n=== CHAPTER 7: CONTROL FLOW (IF-ELSE) ===")

	// Basic if-else
	voterAge := 18
	if voterAge >= 18 {
		fmt.Println("You are eligible to vote.")
	} else {
		fmt.Println("You are not eligible to vote.")
	}

	// if / else if / else with a NESTED if-else block
	score := 82
	if score >= 90 {
		fmt.Println("Grade: A")
	} else if score >= 80 {
		// Runs only when score is 80–89.
		// The inner "else" belongs ONLY to "if score >= 85".
		if score >= 85 {
			fmt.Println("Grade: B+")
		} else {
			fmt.Println("Grade: B")
		}
	} else {
		// Runs for anything below 80
		fmt.Println("Grade: C")
	}
}
