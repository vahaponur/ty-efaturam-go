package tyefaturam

// Note on dates: the API mixes ISO date-only ("2026-05-06") and RFC3339
// date-time ("2026-05-06T11:31:19.119Z") strings depending on the field.
// This package represents both as plain strings so callers can format them
// exactly as the API expects instead of fighting time.Time (de)serialization.

// RecipientInfo describes the invoice/despatch advice recipient.
type RecipientInfo struct {
	TaxID         string         `json:"taxId,omitempty"`
	CountryCode   string         `json:"countryCode,omitempty"`
	City          string         `json:"city,omitempty"`
	District      string         `json:"district,omitempty"`
	Address       string         `json:"address,omitempty"`
	PostalCode    string         `json:"postalCode,omitempty"`
	Phone         string         `json:"phone,omitempty"`
	Email         string         `json:"email,omitempty"`
	Name          string         `json:"name,omitempty"`
	Surname       string         `json:"surname,omitempty"`
	TaxOffice     string         `json:"taxOffice,omitempty"`
	PassengerInfo *PassengerInfo `json:"passengerInfo,omitempty"`
}

// PassengerInfo is used for YOLCUBERABERFATURA scenario invoices.
type PassengerInfo struct {
	PassportNo        string           `json:"passportNo,omitempty"`
	PassportIssueDate string           `json:"passportIssueDate,omitempty"`
	BankInformation   *BankInformation `json:"bankInformation,omitempty"`
}

// BankInformation is reused both inside PassengerInfo and as items of the
// top-level bankInfo array.
type BankInformation struct {
	BankName             string `json:"bankName,omitempty"`
	BankBranchOfficeName string `json:"bankBranchOfficeName,omitempty"`
	AccountType          string `json:"accountType,omitempty"`
	AccountNumber        string `json:"accountNumber,omitempty"`
	PaymentNote          string `json:"paymentNote,omitempty"`
}

// CurrencyInfo describes a non-TRY invoice currency and its exchange rate.
//
// HasExchange and CalculationRate intentionally lack `omitempty`: against a
// live production account, omitting them (rather than sending their zero
// values explicitly) made createEArchive/createOutgoingEInvoice fail with a
// 500 Internal Server Error, suggesting the server does an unchecked
// null-unboxing on these fields when currencyInfo is present at all.
type CurrencyInfo struct {
	Currency        string  `json:"currency,omitempty"`
	HasExchange     bool    `json:"hasExchange"`
	CalculationRate float64 `json:"calculationRate"`
	SourceCurrency  string  `json:"sourceCurrency,omitempty"`
	TargetCurrency  string  `json:"targetCurrency,omitempty"`
	ExchangeDate    string  `json:"exchangeDate,omitempty"`
}

// OrderInfo references the underlying marketplace order. Used both as the
// invoice's singular orderInfo and the despatch advice's orderInfos array.
type OrderInfo struct {
	OrderID   string `json:"orderId,omitempty"`
	OrderDate string `json:"orderDate,omitempty"`
}

// WithholdingTax is used both as an invoice line's singular withholdingTax
// and as items of a TaxWithholdingSummary.SubWithholdingTaxes array.
type WithholdingTax struct {
	TaxAmount   int64   `json:"taxAmount"`
	Percent     float64 `json:"percent"`
	TaxTypeCode string  `json:"taxTypeCode,omitempty"`
	Name        string  `json:"name,omitempty"`
}

// TaxWithholdingSummary is the invoice-level totalWithholdingTax object.
type TaxWithholdingSummary struct {
	TotalTaxAmount      int64            `json:"totalTaxAmount"`
	SubWithholdingTaxes []WithholdingTax `json:"subWithholdingTaxes,omitempty"`
}

// SubTotalTax is a single tax breakdown line inside a TaxSummary.
//
// Percent and TaxUnitPrice intentionally lack `omitempty`; see the
// CurrencyInfo comment above for why (verified against production).
type SubTotalTax struct {
	TaxableAmount          int64   `json:"taxableAmount"`
	TaxAmount              int64   `json:"taxAmount"`
	TaxType                string  `json:"taxType,omitempty"`
	Percent                float64 `json:"percent"`
	TaxUnitPrice           int64   `json:"taxUnitPrice"`
	Name                   string  `json:"name,omitempty"`
	TaxExemptionReason     string  `json:"taxExemptionReason,omitempty"`
	TaxExemptionReasonCode int     `json:"taxExemptionReasonCode,omitempty"`
}

// TaxSummary is reused both as an invoice line's totalTax and as the
// invoice-level totalTax object; both share the same shape.
type TaxSummary struct {
	TotalTaxAmount int64         `json:"totalTaxAmount"`
	SubTotalTaxes  []SubTotalTax `json:"subTotalTaxes,omitempty"`
}

// ExportDelivery is invoiceLines[].exportInfo.delivery.
type ExportDelivery struct {
	City             string `json:"city,omitempty"`
	Country          string `json:"country,omitempty"`
	DeliveryTypeCode string `json:"deliveryTypeCode,omitempty"`
}

// ExportShipment is invoiceLines[].exportInfo.shipment.
type ExportShipment struct {
	RequiredCustomsID string `json:"requiredCustomsId,omitempty"`
	TransportMeanCode string `json:"transportMeanCode,omitempty"`
	PackagingTypeCode string `json:"packagingTypeCode,omitempty"`
	PackagingQuantity int    `json:"packagingQuantity,omitempty"`
}

// ExportInfo carries IHRACAT (export) scenario details for an invoice line.
type ExportInfo struct {
	Delivery *ExportDelivery `json:"delivery,omitempty"`
	Shipment *ExportShipment `json:"shipment,omitempty"`
}

// ExportRegisteredAdditionalInfo is used for IHRACKAYITLI invoice lines.
type ExportRegisteredAdditionalInfo struct {
	LineID            string `json:"lineId,omitempty"`
	RequiredCustomsID string `json:"requiredCustomsId,omitempty"`
}

// TechnologySupportInfo is used for TEKNOLOJIDESTEK invoice lines.
type TechnologySupportInfo struct {
	TechnologySupportType string `json:"technologySupportType,omitempty"`
	Imei                  string `json:"imei,omitempty"`
	Imei2                 string `json:"imei2,omitempty"`
	Imei3                 string `json:"imei3,omitempty"`
}

// MedicineAdditionalInfo is used inside MedicalInvoiceInfo for medicine lines.
type MedicineAdditionalInfo struct {
	GtinNo         string `json:"gtinNo,omitempty"`
	BatchNo        string `json:"batchNo,omitempty"`
	SequenceNo     string `json:"sequenceNo,omitempty"`
	ExpirationDate string `json:"expirationDate,omitempty"`
}

// MedicalDeviceAdditionalInfo is used inside MedicalInvoiceInfo for medical device lines.
type MedicalDeviceAdditionalInfo struct {
	ProductNo         string `json:"productNo,omitempty"`
	BatchNo           string `json:"batchNo,omitempty"`
	SequenceNo        string `json:"sequenceNo,omitempty"`
	ManufacturingDate string `json:"manufacturingDate,omitempty"`
}

// MedicalInvoiceInfo is used for ILAC_TIBBICIHAZ scenario invoice lines.
type MedicalInvoiceInfo struct {
	MedicalProductType          string                        `json:"medicalProductType,omitempty"`
	MedicineAdditionalInfo      []MedicineAdditionalInfo      `json:"medicineAdditionalInfo,omitempty"`
	MedicalDeviceAdditionalInfo []MedicalDeviceAdditionalInfo `json:"medicalDeviceAdditionalInfo,omitempty"`
}

// MarketplaceSaleTypeInvoiceInfo carries marketplace product-owner details
// for HKS/HKSSATIS/HKSKOMISYONCU scenario invoice lines.
type MarketplaceSaleTypeInvoiceInfo struct {
	TagNo             string `json:"tagNo,omitempty"`
	ProductOwnerName  string `json:"productOwnerName,omitempty"`
	ProductOwnerTaxID string `json:"productOwnerTaxId,omitempty"`
}

// InvoiceLine is a single line item of an outgoing e-invoice or e-archive.
type InvoiceLine struct {
	UnitCode        string  `json:"unitCode"`
	Quantity        float64 `json:"quantity"`
	TotalAmount     int64   `json:"totalAmount"`
	TaxAmount       int64   `json:"taxAmount"`
	TaxableAmount   int64   `json:"taxableAmount"`
	TaxPercent      float64 `json:"taxPercent"`
	TaxName         string  `json:"taxName,omitempty"`
	TaxCode         string  `json:"taxCode,omitempty"`
	ItemName        string  `json:"itemName"`
	UnitPriceAmount int64   `json:"unitPriceAmount"`
	// TotalDiscountAmount intentionally lacks `omitempty`; see the
	// CurrencyInfo comment above for why (verified against production).
	TotalDiscountAmount            int64                           `json:"totalDiscountAmount"`
	WithholdingTax                 *WithholdingTax                 `json:"withholdingTax,omitempty"`
	TotalTax                       *TaxSummary                     `json:"totalTax,omitempty"`
	ExportInfo                     *ExportInfo                     `json:"exportInfo,omitempty"`
	OriginCode                     string                          `json:"originCode,omitempty"`
	ExportRegisteredAdditionalInfo *ExportRegisteredAdditionalInfo `json:"exportRegisteredAdditionalInfo,omitempty"`
	TechnologySupportInfo          *TechnologySupportInfo          `json:"technologySupportInfo,omitempty"`
	MedicalInvoiceInfo             *MedicalInvoiceInfo             `json:"medicalInvoiceInfo,omitempty"`
	MarketplaceSaleTypeInvoiceInfo *MarketplaceSaleTypeInvoiceInfo `json:"marketplaceSaleTypeInvoiceInfo,omitempty"`
	MicroExportRequiredCustomsID   string                          `json:"microExportRequiredCustomsId,omitempty"`
	ChargeUnitSerialNo             string                          `json:"chargeUnitSerialNo,omitempty"`
}

// InvoiceTotal is the invoiceTotal object.
//
// AllowanceTotalAmount intentionally lacks `omitempty`; see the
// CurrencyInfo comment above for why (verified against production).
type InvoiceTotal struct {
	LineExtensionAmount  int64 `json:"lineExtensionAmount"`
	TaxExclusiveAmount   int64 `json:"taxExclusiveAmount"`
	TaxInclusiveAmount   int64 `json:"taxInclusiveAmount"`
	PayableAmount        int64 `json:"payableAmount"`
	AllowanceTotalAmount int64 `json:"allowanceTotalAmount"`
}

// DispatchReference is an item of the invoice-level dispatchInfos array,
// linking the invoice back to a despatch advice.
type DispatchReference struct {
	DispatchID   string `json:"dispatchId,omitempty"`
	DispatchDate string `json:"dispatchDate,omitempty"`
}

// InvoiceDeliveryInfo is the invoice-level deliveryInfo object, describing
// the carrier for internet sales e-archive invoices (mandatory since
// 2024-07-01 when paymentInfo.purchaseUrl is set).
type InvoiceDeliveryInfo struct {
	CarrierTaxID   string `json:"carrierTaxId,omitempty"`
	CarrierName    string `json:"carrierName,omitempty"`
	CarrierSurname string `json:"carrierSurname,omitempty"`
	SentAt         string `json:"sentAt,omitempty"`
}

// BillingReference references a prior invoice (e.g. for IADE credit notes).
type BillingReference struct {
	InvoiceID string          `json:"invoiceId,omitempty"`
	IssueDate string          `json:"issueDate,omitempty"`
	TypeCode  InvoiceTypeCode `json:"typeCode,omitempty"`
}

// MarketplaceExpense is an item of the marketplaceExpenses array.
type MarketplaceExpense struct {
	Type   string  `json:"type,omitempty"`
	Rate   float64 `json:"rate"`
	Amount int64   `json:"amount"`
}

// EsuReportInfo is an item of ChargeInfo.EsuReportInfo (electric vehicle charging).
type EsuReportInfo struct {
	ID   string `json:"id,omitempty"`
	Date string `json:"date,omitempty"`
}

// ChargeInfo carries electric vehicle charging (SARJ/SARJANLIK) details.
type ChargeInfo struct {
	LicensePlate            string          `json:"licensePlate,omitempty"`
	StartAt                 string          `json:"startAt,omitempty"`
	EndAt                   string          `json:"endAt,omitempty"`
	VehicleIdentificationNo string          `json:"vehicleIdentificationNo,omitempty"`
	EsuReportInfo           []EsuReportInfo `json:"esuReportInfo,omitempty"`
}

// PaymentInfo carries payment details; purchaseUrl and the payment fields
// are mandatory for internet sales e-archive invoices since 2024-07-01.
type PaymentInfo struct {
	PurchaseURL      string       `json:"purchaseUrl,omitempty"`
	PaymentAgentName string       `json:"paymentAgentName,omitempty"`
	PaymentType      string       `json:"paymentType,omitempty"`
	PaymentDate      string       `json:"paymentDate,omitempty"`
	PaymentDueDate   string       `json:"paymentDueDate,omitempty"`
	PaymentMeans     PaymentMeans `json:"paymentMeans,omitempty"`
	InstructionNote  string       `json:"instructionNote,omitempty"`
}

// PublicInvoicePaymentInfo carries payer bank details for KAMU (public) invoices.
type PublicInvoicePaymentInfo struct {
	BankName             string `json:"bankName,omitempty"`
	BankBranchOfficeName string `json:"bankBranchOfficeName,omitempty"`
	AccountType          string `json:"accountType,omitempty"`
	AccountNumber        string `json:"accountNumber,omitempty"`
	PayerTaxID           string `json:"payerTaxId,omitempty"`
}

// IntermediaryInfo describes a marketplace/intermediary party on the invoice.
type IntermediaryInfo struct {
	TaxID       string `json:"taxId,omitempty"`
	Title       string `json:"title,omitempty"`
	Alias       string `json:"alias,omitempty"`
	Country     string `json:"country,omitempty"`
	CountryCode string `json:"countryCode,omitempty"`
	City        string `json:"city,omitempty"`
	District    string `json:"district,omitempty"`
}

// Pagination is a generic page request used by search endpoints.
type Pagination struct {
	Page int      `json:"page"`
	Size int      `json:"size"`
	Sort []string `json:"sort,omitempty"`
}

// SearchResponse is the generic paged response shape used by the
// searchIncomingEInvoice and searchIncomingDespatchAdvice endpoints.
type SearchResponse[T any] struct {
	PageSize       int32 `json:"pageSize"`
	CurrentPage    int32 `json:"currentPage"`
	TotalPageCount int32 `json:"totalPageCount"`
	TotalCount     int64 `json:"totalCount"`
	Content        []T   `json:"content"`
}
