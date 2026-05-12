package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"os"
)

func main() {
	migFile := "migrations/20260418000001_logistic_workflow.up.sql"
	schemaFile := "migrations/sql_full/schema.sql"

	content, err := ioutil.ReadFile(migFile)
	if err != nil {
		log.Fatalf("Error reading mig file: %v", err)
	}

	f, err := os.OpenFile(schemaFile, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("Error opening schema file: %v", err)
	}
	defer f.Close()

	if _, err := f.WriteString("\n\n" + string(content)); err != nil {
		log.Fatalf("Error writing to schema: %v", err)
	}

	fmt.Println("Successfully appended logistic_workflow mig to schema.sql")
}
