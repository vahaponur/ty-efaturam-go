package tyefaturam

import (
	"fmt"
	"strconv"
	"strings"
)

// Source identifies where an invoice/despatch advice was issued from.
type Source string

const (
	SourcePortal  Source = "PORTAL"
	SourceWeb     Source = "WEB"
	SourceMobile  Source = "MOBILE"
	SourcePartner Source = "PARTNER" // Correct value for marketplace integrators.
)

// PaymentMeans describes the payment method used (paymentInfo.paymentMeans).
type PaymentMeans string

const (
	PaymentMeansCreditCard PaymentMeans = "CREDIT_CARD"
	PaymentMeansEFT        PaymentMeans = "EFT"
	PaymentMeansOnDelivery PaymentMeans = "ON_DELIVERY"
	PaymentMeansMediator   PaymentMeans = "MEDIATOR"
	PaymentMeansOther      PaymentMeans = "OTHER"
)

// GibStatus is the GİB (Revenue Administration) reporting status for
// e-Archive invoices.
type GibStatus string

const (
	GibStatusReported          GibStatus = "REPORTED"
	GibStatusReadyToBeReported GibStatus = "READY_TO_BE_REPORTED"
)

// InvoiceType is the invoice scenario.
type InvoiceType string

const (
	InvoiceTypeEArsivFatura       InvoiceType = "EARSIVFATURA"
	InvoiceTypeTemelFatura        InvoiceType = "TEMELFATURA"
	InvoiceTypeTicariFatura       InvoiceType = "TICARIFATURA"
	InvoiceTypeTemelIrsaliye      InvoiceType = "TEMELIRSALIYE"
	InvoiceTypeHKS                InvoiceType = "HKS"
	InvoiceTypeIhracat            InvoiceType = "IHRACAT"
	InvoiceTypeKamu               InvoiceType = "KAMU"
	InvoiceTypeEnerji             InvoiceType = "ENERJI"
	InvoiceTypeIlacTibbiCihaz     InvoiceType = "ILAC_TIBBICIHAZ"
	InvoiceTypeYolcuBeraberFatura InvoiceType = "YOLCUBERABERFATURA"
)

// InvoiceTypeCode is the invoice/despatch line type code.
type InvoiceTypeCode string

const (
	InvoiceTypeCodeSatis            InvoiceTypeCode = "SATIS"
	InvoiceTypeCodeIade             InvoiceTypeCode = "IADE"
	InvoiceTypeCodeTevkifat         InvoiceTypeCode = "TEVKIFAT"
	InvoiceTypeCodeIstisna          InvoiceTypeCode = "ISTISNA"
	InvoiceTypeCodeOzelMatrah       InvoiceTypeCode = "OZELMATRAH"
	InvoiceTypeCodeIhracKayitli     InvoiceTypeCode = "IHRACKAYITLI"
	InvoiceTypeCodeTevkifatIade     InvoiceTypeCode = "TEVKIFATIADE"
	InvoiceTypeCodeSevk             InvoiceTypeCode = "SEVK"
	InvoiceTypeCodeMatbudan         InvoiceTypeCode = "MATBUDAN"
	InvoiceTypeCodeKonaklamaVergisi InvoiceTypeCode = "KONAKLAMAVERGISI"
	InvoiceTypeCodeSarj             InvoiceTypeCode = "SARJ"
	InvoiceTypeCodeSarjAnlik        InvoiceTypeCode = "SARJANLIK"
	InvoiceTypeCodeTeknolojiDestek  InvoiceTypeCode = "TEKNOLOJIDESTEK"
	InvoiceTypeCodeKomisyoncu       InvoiceTypeCode = "KOMISYONCU"
	InvoiceTypeCodeHksSatis         InvoiceTypeCode = "HKSSATIS"
	InvoiceTypeCodeHksKomisyoncu    InvoiceTypeCode = "HKSKOMISYONCU"
)

// AliasType is the taxpayer's registered alias (PK) type.
type AliasType string

const (
	AliasTypeInvoice        AliasType = "INVOICE"
	AliasTypeDespatchAdvice AliasType = "DESPATCH_ADVICE"
)

// ResponseType is used when answering an incoming e-invoice.
type ResponseType string

const (
	ResponseTypeApproved     ResponseType = "APPROVED"
	ResponseTypeAutoApproved ResponseType = "AUTO_APPROVED"
	ResponseTypeDenied       ResponseType = "DENIED"
	ResponseTypeReturned     ResponseType = "RETURNED"
)

// DespatchResponseType is used when answering an incoming despatch advice.
type DespatchResponseType string

const (
	DespatchResponseApproved           DespatchResponseType = "APPROVED"
	DespatchResponseApprovedComplained DespatchResponseType = "APPROVED_COMPLAINED"
	DespatchResponseDamagedRejected    DespatchResponseType = "DAMAGED_REJECTED"
	DespatchResponseIncorrectAmount    DespatchResponseType = "INCORRECT_AMOUNT"
)

// DocumentType identifies the kind of document to download.
type DocumentType string

const (
	DocumentTypeEArchive           DocumentType = "EARCHIVE"
	DocumentTypeEInvoice           DocumentType = "EINVOICE"
	DocumentTypeIncomingEInvoice   DocumentType = "INCOMING_EINVOICE"
	DocumentTypeSentReply          DocumentType = "SENT_REPLY"
	DocumentTypeReceivedReply      DocumentType = "RECEIVED_REPLY"
	DocumentTypeDespatchAdvice     DocumentType = "DESPATCHADVICE"
	DocumentTypeIncomingDespatch   DocumentType = "INCOMING_DESPATCH"
	DocumentTypeIncomingReceiptAdv DocumentType = "INCOMING_RECEIPTADVICE"
	DocumentTypeReceiptAdvice      DocumentType = "RECEIPTADVICE"
)

// FileExtension is an accepted document download format.
type FileExtension string

const (
	FileExtensionXML  FileExtension = "xml"
	FileExtensionPDF  FileExtension = "pdf"
	FileExtensionHTML FileExtension = "html"
)

// ExternalCancellationType describes how an invoice was cancelled outside the API.
type ExternalCancellationType string

const (
	ExternalCancellationKEP       ExternalCancellationType = "KEP"
	ExternalCancellationNotary    ExternalCancellationType = "NOTARY"
	ExternalCancellationGibPortal ExternalCancellationType = "GIB_PORTAL"
)

// RemainingCreditStatus reflects how much invoicing credit (kontör) is left.
type RemainingCreditStatus string

const (
	RemainingCreditSufficient RemainingCreditStatus = "SUFFICIENT"
	RemainingCreditLow        RemainingCreditStatus = "LOW"
	RemainingCreditRanOut     RemainingCreditStatus = "RAN_OUT"
)

// Status is the document processing status code returned by the API.
//
// See https://developers.trendyolefaturam.com/OpenApi/Enum%20ve%20Kod%20A%C3%A7%C4%B1klamalar%C4%B1/variables-info
type Status int

const (
	StatusProcessing        Status = 10  // İşleniyor
	StatusPreparingDocument Status = 20  // Doküman Hazırlanıyor
	StatusDocumentError     Status = 29  // Döküman Hatası
	StatusCreated           Status = 30  // Oluşturuldu
	StatusSentToGib         Status = 40  // GİB'e Gönderildi (e-Fatura ve e-İrsaliyeler için)
	StatusAwaitingReply     Status = 50  // Yanıt Bekleniyor (Ticari faturalar ve e-İrsaliyeler için)
	StatusRejecting         Status = 100 // Reddediliyor (Yanıt verilenler için)
	StatusRejected          Status = 105 // Reddedildi (Yanıt verilenler için)
	StatusApproving         Status = 200 // Onaylanıyor (Yanıt verilenler için)
	StatusApproved          Status = 205 // Onaylandı (nihai statü)
	StatusCancelled         Status = 305 // İptal Edildi (e-Arşiv iptali)
	StatusFailed            Status = 405 // Hatalı
)

// UnmarshalJSON accepts both a JSON number and a JSON string containing a
// number: verified against production, createEArchive returns status as a
// string (e.g. "20") even though the docs list the values as bare integers.
func (s *Status) UnmarshalJSON(data []byte) error {
	if n, err := strconv.Atoi(strings.Trim(string(data), `"`)); err == nil {
		*s = Status(n)
		return nil
	}
	return fmt.Errorf("tyefaturam: invalid Status value %s", data)
}
