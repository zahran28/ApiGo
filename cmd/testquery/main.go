package main

import (
	"fmt"
	"zaza/internal/pkg/validator"
)

func main() {
    fmt.Println("Test 3: Email validator on empty string (without omitempty)")
    type T struct {
        Email string `validate:"email"`
    }
    errs := validator.Validate(T{Email: ""})
    fmt.Printf("Errors for empty email: %+v\n", errs)

    fmt.Println("\nTest 4: Email validator on invalid string")
    errs2 := validator.Validate(T{Email: "invalid"})
    fmt.Printf("Errors for invalid email: %+v\n", errs2)
}

