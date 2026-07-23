# ty-efaturam-go

Unofficial Go client for the [Trendyol E-Faturam API](https://developers.trendyolefaturam.com/OpenApi/trendyol-e-faturam-entegrasyon-dokumani).

Covers every endpoint documented in the OpenAPI reference: Auth, Mükellef
Sorgulama, eArşiv, Giden eFatura, Gelen eFatura, İrsaliye, and Diğer.

## Install

```
go get github.com/vahaponur/ty-efaturam-go
```

## Usage

```go
client := tyefaturam.New() // stage (test) gateway by default

if _, err := client.SignIn(ctx, "user@example.com", "password"); err != nil {
	log.Fatal(err)
}

invoice, err := client.CreateEArchive(ctx, tyefaturam.CreateInvoiceRequest{
	AutoInvoiceID: true,
	CompanyID:     1000001,
	UserID:        1,
	Source:        tyefaturam.SourcePartner,
	RecipientInfo: tyefaturam.RecipientInfo{
		TaxID:   "1234567890",
		Name:    "Ahmet",
		Surname: "Yılmaz",
	},
	InvoiceInfo: tyefaturam.InvoiceInfo{
		InvoiceType:     tyefaturam.InvoiceTypeEArsivFatura,
		InvoiceTypeCode: tyefaturam.InvoiceTypeCodeSatis,
	},
	InvoiceLines: []tyefaturam.InvoiceLine{{
		UnitCode: "C62", Quantity: 1, ItemName: "Ürün",
		UnitPriceAmount: 10000, TotalAmount: 10000,
		TaxableAmount: 10000, TaxPercent: 20, TaxAmount: 2000,
	}},
	TotalTax: tyefaturam.TaxSummary{TotalTaxAmount: 2000},
	InvoiceTotal: tyefaturam.InvoiceTotal{
		LineExtensionAmount: 10000, TaxExclusiveAmount: 10000,
		TaxInclusiveAmount: 12000, PayableAmount: 12000,
	},
})
```

For production, use `tyefaturam.New(tyefaturam.WithBaseURL(tyefaturam.ProdBaseURL))`.

All monetary amounts are integers in **kuruş** (1/100 TL), per the API docs
(e.g. 114.55 TL is sent as `11455`).

## Endpoints

| Group | Methods |
|---|---|
| Auth | `SignIn` |
| Mükellef Sorgulama | `GetAllTaxpayersDownloadUrl`, `GetTaxPayersByTaxId` |
| eArşiv | `CreateEArchive`, `CreateEArchiveByFile`, `GetEArchiveStatus`, `CancelEArchive` |
| Giden eFatura | `CreateOutgoingEInvoice`, `CreateOutgoingEInvoiceByFile`, `GetOutgoingEInvoiceStatus`, `GetSentReply`, `ReSendOutgoingEInvoice` |
| Gelen eFatura | `GetReceivedReply`, `ReplyIncomingEInvoice`, `SearchIncomingEInvoice` |
| İrsaliye | `CreateDespatchAdvice`, `GetOutgoingDespatchAdviceStatus`, `ReplyIncomingDespatchAdvice`, `SearchIncomingDespatchAdvice` |
| Diğer | `GetApplicationStatusByTaxId`, `GetPermanentDocumentDownloadUrl`, `GetTemporaryDocumentDownloadUrl`, `GetRemainingCreditByCustomerId` |

`GetApplicationStatusByTaxId` and `GetRemainingCreditByCustomerId` are only
relevant for **Pazaryeri Entegratörü** (marketplace integrator) accounts.

## A note on authentication headers

The `signIn` endpoint documentation states that the access and refresh
tokens are returned via response headers, without naming them. This has been
verified against a live production account: the tokens come back as
`X-Access-Token` / `X-Refresh-Token`, and the access token must be sent back
on subsequent requests as `Authorization: Bearer <token>` — which is exactly
what `SignIn` and `Client` do by default. `signin_test.go` (`integration`
build tag) exercises this end-to-end against `ProdBaseURL`.

`SignInResult.Headers` always contains the full raw response header set. If
your account returns the token under a different header name, read it from
there and set it explicitly:

```go
result, _ := client.SignIn(ctx, email, password)
client.SetAccessToken(result.Headers.Get("X-Some-Other-Header"))
```

Use `WithAuthHeader(header, scheme)` at construction time if the header name
or scheme (e.g. no "Bearer" prefix) needs to be changed for every request.

## Testing

`go test ./...` runs only offline/unit checks. `signin_test.go` is gated
behind the `integration` build tag because it makes a real call against
`ProdBaseURL`. Fill in `.env` (gitignored) with real credentials and run:

```
go test -tags integration -run TestSignIn -v .
```

It signs in, logs the raw response headers (for verifying header detection
if your account differs), and makes one authenticated read-only call
(`GetAllTaxpayersDownloadUrl`) to confirm the token round-trips correctly.

## Errors

Non-2xx responses are returned as `*tyefaturam.APIError`, exposing
`StatusCode` and the raw response `Body`.

```go
var apiErr *tyefaturam.APIError
if errors.As(err, &apiErr) {
	fmt.Println(apiErr.StatusCode, string(apiErr.Body))
}
```
