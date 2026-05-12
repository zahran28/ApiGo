package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"zaza/internal/pkg/midtrans"

	"github.com/joho/godotenv"
	"os"
)

func main() {
	// 1. Load .env file
	if err := godotenv.Load(".env"); err != nil {
		log.Println("Note: .env file not found or couldn't be loaded.", err)
	}

	serverKey := os.Getenv("MIDTRANS_SERVER_KEY")
	if serverKey == "" {
		log.Fatal("MIDTRANS_SERVER_KEY is empty. Please set it in your .env file with your Midtrans Sandbox Server Key.")
	}

	fmt.Println("Starting Midtrans Sandbox test...")

	// 2. Initialize Payment Gateway Wrapper (Sandbox mode)
	isProduction := false 
	gateway := midtrans.NewClient(serverKey, isProduction)

	orderID := fmt.Sprintf("TEST-ORDER-%d", time.Now().Unix())

	// 3. Create a Dummy Charge Request
	req := &midtrans.ChargeRequest{
		OrderID:      orderID,
		GrossAmount:  150000,
		PaymentType:  "bank_transfer",
		BankTransfer: "bca",
		CustomerDetail: &midtrans.CustomerDetail{
			FName: "Budi",
			LName: "Santoso",
			Email: "budi@sandbox.com",
			Phone: "08123456789",
		},
		ItemDetails: []midtrans.ItemDetail{
			{
				ID:    "ITEM-01",
				Price: 150000,
				Qty:   1,
				Name:  "Test Product Sandbox",
			},
		},
	}

	fmt.Printf("Creating Charge for Order: %s | Bank: %s | Amount: %d\n", req.OrderID, req.BankTransfer, req.GrossAmount)

	// 4. Hit Midtrans Core API
	resp, err := gateway.CreateCharge(context.Background(), req)
	if err != nil {
		log.Fatalf("❌ Failed to create charge: %v", err)
	}

	// 5. Output Result
	fmt.Println("\n✅ Successfully created charge in Midtrans Sandbox!")
	fmt.Println("-----------------------------------------------------")
	fmt.Printf("Status Code       : %s\n", resp.StatusCode)
	fmt.Printf("Status Message    : %s\n", resp.StatusMessage)
	fmt.Printf("Transaction ID    : %s\n", resp.TransactionID)
	fmt.Printf("Gross Amount      : %s\n", resp.GrossAmount)
	fmt.Printf("Payment Type      : %s\n", resp.PaymentType)
	fmt.Printf("Transaction Status: %s\n", resp.TransactionStatus)
	
	if len(resp.VaNumbers) > 0 {
		fmt.Printf("VA Number (BCA)   : %s\n", resp.VaNumbers[0].VANumber)
	} else if resp.PermataVaNumber != "" {
		fmt.Printf("VA Number (Permata): %s\n", resp.PermataVaNumber)
	}
	fmt.Println("-----------------------------------------------------")
	fmt.Println("You can check your Midtrans Sandbox Dashboard to verify this transaction.")
}
