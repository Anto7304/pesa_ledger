package main

import "fmt"

// package level constants
// untyped constant
const (
	appName    = "PesaLedger"
	appVersion = "v0.1.0"
	currency   = "KES"
	exciseRate = 15
)

// we never use float in money we use int64
// typed constants
const (
	defaultFeeCents int64 = 5000
	maximumTransfer int64 = 15_000_000
	minimumTransfer int64 = 1000
)

func main() {
	var walletBalance int64
	var transactionCount int
	var errorState bool

	//simulating opening wallet balance of KES 25000.50 to 25_000_050cents
	var openingDeposit int64 = 2_500_050
	walletBalance = walletBalance + openingDeposit

	//simulating a transfer request
	transferAmount := int64(500_000)

	//excise duty using only int only no floats
	feecents := defaultFeeCents
	exerciseCents := (feecents * exciseRate) / 100
	totalDebitCents := transferAmount + feecents + exerciseCents

	//explixcit comparison
	canTransfer := transferAmount >= minimumTransfer && totalDebitCents <= maximumTransfer && walletBalance >= totalDebitCents

	//Rune status flag
	var statusFlag rune = 'P' //P=pending
	if canTransfer {
		walletBalance -= totalDebitCents
		transactionCount++
		statusFlag = 'C' //C = completed
	} else {
		errorState = true
		statusFlag = 'F' //F = failed

	}

	//explicit type conversion for display only
	displayAmount := float64(transferAmount) / 100
	displayFee := float64(feecents) / 100
	displayExcise := float64(exerciseCents) / 100
	displayTotal := float64(totalDebitCents) / 100
	displayBalnce := float64(walletBalance) / 100

	// Raw string literal receipt template (chapter 2)
	receiptTemplate := `==============================
	%s (%s) - Transfer Recipt
	=======================================
	Status Flag :%c
	Transaction Count : %d
	Error flag : %t
	----------------------------------------
	Amount : %s %.2f
	Fee : %s %.2f
	Excise (15%%) : %s %.2f
	Total Debit : %s %.2f
	----------------------------------------
	New Balance : %s %.2f
	========================================
	`
	fmt.Printf(receiptTemplate, appName, appVersion, statusFlag, transactionCount, errorState, currency, displayAmount, currency, displayFee,
		currency, displayExcise, currency, displayTotal, currency, displayBalnce)

}
