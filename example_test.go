package tyefaturam_test

import (
	"context"
	"fmt"
	"log"

	tyefaturam "github.com/vahaponur/ty-efaturam-go"
)

// This example is not executed by `go test` (no "Output:" comment) — it only
// documents the typical sign-in + create invoice flow and is compiled to
// keep it in sync with the API.
func Example() {
	ctx := context.Background()

	client := tyefaturam.New() // defaults to the stage (test) gateway

	if _, err := client.SignIn(ctx, "user@example.com", "password"); err != nil {
		log.Fatal(err)
	}

	invoice, err := client.CreateOutgoingEInvoice(ctx, tyefaturam.CreateInvoiceRequest{
		AutoInvoiceID: true,
		CompanyID:     1000001,
		UserID:        1,
		Source:        tyefaturam.SourcePartner,
		RecipientInfo: tyefaturam.RecipientInfo{
			TaxID:   "1234567890",
			Name:    "Ahmet",
			Surname: "Yılmaz",
			City:    "İstanbul",
		},
		InvoiceInfo: tyefaturam.InvoiceInfo{
			InvoiceType:     tyefaturam.InvoiceTypeEArsivFatura,
			InvoiceTypeCode: tyefaturam.InvoiceTypeCodeSatis,
		},
		InvoiceLines: []tyefaturam.InvoiceLine{
			{
				UnitCode:        "C62",
				Quantity:        1,
				ItemName:        "Ürün",
				UnitPriceAmount: 10000, // 100.00 TL, in kuruş
				TotalAmount:     10000,
				TaxableAmount:   10000,
				TaxPercent:      20,
				TaxAmount:       2000,
			},
		},
		TotalTax: tyefaturam.TaxSummary{
			TotalTaxAmount: 2000,
		},
		InvoiceTotal: tyefaturam.InvoiceTotal{
			LineExtensionAmount: 10000,
			TaxExclusiveAmount:  10000,
			TaxInclusiveAmount:  12000,
			PayableAmount:       12000,
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(invoice.InvoiceUUID)
}
