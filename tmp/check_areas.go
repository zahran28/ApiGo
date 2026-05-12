package main

import (
	"context"
	"fmt"
	"log"
	"zaza/internal/pkg/logistics/biteship"
)

func main() {
	apiKey := "biteship_test.eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJuYW1lIjoiemF6YS1hcGktdjEiLCJ1c2VySWQiOiI2OWJmZTg3Nzk3YTQyNzdhZDRjOGZjNWEiLCJpYXQiOjE3NzQzNjMzOTR9.FfrPGg8QWEXqzMtqJoc5I4dRVriBBOki8_VmJN5I_RA"
	baseURL := "https://api.biteship.com"
	client := biteship.NewBiteshipClient(apiKey, baseURL)

	areas, err := client.SearchAreas(context.Background(), "Jakarta Selatan")
	if err != nil {
		log.Fatal(err)
	}

	for _, a := range areas {
		fmt.Printf("ID: %s, Name: %s, Postal: %s\n", a.ID, a.Name, a.Postal)
	}
}
