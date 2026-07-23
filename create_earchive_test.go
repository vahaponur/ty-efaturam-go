//go:build integration

// This file makes a real network call against the production gateway and is
// therefore excluded from normal `go test ./...` runs via the "integration"
// build tag. Fill in .env (TY_EFATURAM_EMAIL / TY_EFATURAM_PASSWORD) and run:
//
//	go test -tags integration -run TestCreateEArchive_Davetiye -v .
package tyefaturam_test

import (
	"context"
	"os"
	"testing"
	"time"

	tyefaturam "github.com/vahaponur/ty-efaturam-go"
)

// TestCreateEArchive_Davetiye signs in against production and creates a real
// e-Arşiv invoice for 100 units of "Davetiye" at 1 TL each (KDV %20), using
// the standard placeholder TCKN (11111111111) for an unknown recipient. This
// is a smoke test for CreateEArchive end-to-end; cancel the resulting
// invoice manually afterwards (CancelEArchive or the portal) if needed.
func TestCreateEArchive_Davetiye(t *testing.T) {
	loadDotEnv(t)

	email := os.Getenv("TY_EFATURAM_EMAIL")
	password := os.Getenv("TY_EFATURAM_PASSWORD")
	if email == "" || password == "" {
		t.Skip("TY_EFATURAM_EMAIL / TY_EFATURAM_PASSWORD not set (see .env), skipping")
	}

	client := tyefaturam.New(tyefaturam.WithBaseURL(tyefaturam.ProdBaseURL))

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if _, err := client.SignIn(ctx, email, password); err != nil {
		t.Fatalf("SignIn: %v", err)
	}

	const (
		companyID int64 = 91736000001
		userID    int64 = 88114

		quantity        = 100
		unitPriceKurus  = 100   // 1.00 TL
		lineTotalKurus  = 10000 // quantity * unitPriceKurus, 100.00 TL
		taxPercent      = 20
		taxAmountKurus  = 2000  // 20.00 TL
		grossTotalKurus = 12000 // lineTotalKurus + taxAmountKurus
	)

	lineTax := tyefaturam.TaxSummary{
		TotalTaxAmount: taxAmountKurus,
		SubTotalTaxes: []tyefaturam.SubTotalTax{
			{
				TaxableAmount: lineTotalKurus,
				TaxAmount:     taxAmountKurus,
				TaxType:       "KDV",
				Percent:       taxPercent,
				Name:          "KDV %20",
			},
		},
	}

	invoice, err := client.CreateEArchive(ctx, tyefaturam.CreateInvoiceRequest{
		AutoInvoiceID: true,
		CompanyID:     companyID,
		UserID:        userID,
		Source:        tyefaturam.SourcePortal,
		Notes:         []string{},
		RecipientInfo: tyefaturam.RecipientInfo{
			TaxID:       "11111111111", // unknown-recipient placeholder TCKN
			CountryCode: "TR",
			// Uppercase Turkish province/district names, matching the
			// format that worked against a real production request.
			City:       "İSTANBUL",
			District:   "KADIKÖY",
			Address:    "Test Mahallesi Test Sokak No:1",
			PostalCode: "34700",
			Phone:      "5551234567",
			Email:      "test@example.com",
			Name:       "Ahmet",
			Surname:    "Yılmaz",
		},
		CurrencyInfo: &tyefaturam.CurrencyInfo{
			Currency: "TRY",
		},
		InvoiceInfo: tyefaturam.InvoiceInfo{
			InvoiceType:     tyefaturam.InvoiceTypeEArsivFatura,
			InvoiceTypeCode: tyefaturam.InvoiceTypeCodeSatis,
		},
		InvoiceLines: []tyefaturam.InvoiceLine{
			{
				UnitCode:        "C62",
				Quantity:        quantity,
				ItemName:        "Davetiye",
				UnitPriceAmount: unitPriceKurus,
				TotalAmount:     lineTotalKurus,
				TaxableAmount:   lineTotalKurus,
				TaxPercent:      taxPercent,
				TaxAmount:       taxAmountKurus,
				TaxName:         "KDV",
				// A production 500 was traced to this being nil: the API
				// appears to require the line-level totalTax to be
				// populated consistently with the invoice-level one.
				TotalTax: &lineTax,
			},
		},
		TotalTax: lineTax,
		InvoiceTotal: tyefaturam.InvoiceTotal{
			LineExtensionAmount: lineTotalKurus,
			TaxExclusiveAmount:  lineTotalKurus,
			TaxInclusiveAmount:  grossTotalKurus,
			PayableAmount:       grossTotalKurus,
		},
	})
	if err != nil {
		t.Fatalf("CreateEArchive: %v", err)
	}

	t.Logf("created invoice: id=%d invoiceId=%s invoiceUuid=%s status=%d", invoice.ID, invoice.InvoiceID, invoice.InvoiceUUID, invoice.Status)
}
