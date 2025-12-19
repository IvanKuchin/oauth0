package main

import (
	"fmt"
	"net/http"
)

// 1. Our function type
type StringMod func(string) string

// 2. Wrapper A: Adds Brackets [ ]
func BracketWrapper(next StringMod) StringMod {
	fmt.Println("Setting up Bracket Wrapper")
	return func(input string) string {
		fmt.Println("Entering Brackets")
		result := next(input) // Call the next one in line
		fmt.Println("Exiting Brackets")
		return "[" + result + "]"
	}
}

// 3. Wrapper B: Adds Stars **
func StarWrapper(next StringMod) StringMod {
	fmt.Println("Setting up Star Wrapper")
	return func(input string) string {
		fmt.Println("Entering Stars")
		result := next(input) // Call the next one in line
		fmt.Println("Exiting Stars")
		return "*" + result + "*"
	}
}

func SecretHeaderMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Add the header here...
		w.Header().Set("X-Secret-Header", "42")

		// 2. Call the next handler...
		next.ServeHTTP(w, r)

		// 3. Print the message after it's done...
		fmt.Println("SecretHeaderMiddleware: Completed handling request")
	})
}

func main() {
	// The Core Logic
	base := func(s string) string {
		fmt.Println("  Processing Base Logic")
		return s
	}

	// --- THE BUILDING PHASE ---
	// We nest them: Brackets( Stars( Base ) )
	// Think of it like an onion: Brackets is the outer skin, Stars is middle, Base is core.
	chainedFunc := BracketWrapper(StarWrapper(base))

	// print chainedFunc structure
	fmt.Printf("Chained Function Structure: %+v\n", chainedFunc)

	fmt.Println("--- START EXECUTION ---")
	finalResult := chainedFunc("Hello")
	fmt.Println("--- END EXECUTION ---")

	fmt.Println("Final String:", finalResult)
}
