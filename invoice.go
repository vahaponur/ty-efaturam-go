package tyefaturam

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
)

// InvoiceInfo is the invoiceInfo object required by CreateInvoiceRequest.
type InvoiceInfo struct {
	InvoiceType     InvoiceType     `json:"invoiceType,omitempty"`
	InvoiceTypeCode InvoiceTypeCode `json:"invoiceTypeCode,omitempty"`
	// InvoiceID must be set (16 chars, e.g. "ABC2024000000001") when
	// CreateInvoiceRequest.AutoInvoiceID is false.
	InvoiceID   string `json:"invoiceId,omitempty"`
	InvoiceUUID string `json:"invoiceUuid,omitempty"`
}

// CreateInvoiceRequest is the shared request body for createOutgoingEInvoice
// (POST /api/invoice/documents/outgoing-einvoice) and createEArchive
// (POST /api/invoice/documents/earchive). A few fields (TargetAlias,
// IntermediaryInfo, PublicInvoicePaymentInfo) only apply to
// createOutgoingEInvoice and are ignored by createEArchive.
type CreateInvoiceRequest struct {
	// AutoInvoiceID defaults to true server-side when omitted. Set to false
	// and populate InvoiceInfo.InvoiceID to assign your own 16 char number.
	AutoInvoiceID    bool   `json:"autoInvoiceId"`
	XsltCode         string `json:"xsltCode,omitempty"`
	CompanyID        int64  `json:"companyId"`
	LocalReferenceID string `json:"localReferenceId,omitempty"`
	// Prefix is a 3 uppercase alphanumeric character invoice series prefix.
	Prefix string `json:"prefix,omitempty"`
	UserID int64  `json:"userId"`
	// Source should be SourcePartner for marketplace integrators.
	Source              Source                 `json:"source"`
	Notes               []string               `json:"notes,omitempty"`
	RecipientInfo       RecipientInfo          `json:"recipientInfo"`
	CurrencyInfo        *CurrencyInfo          `json:"currencyInfo,omitempty"`
	InvoiceInfo         InvoiceInfo            `json:"invoiceInfo"`
	InvoiceLines        []InvoiceLine          `json:"invoiceLines"`
	TotalTax            TaxSummary             `json:"totalTax"`
	TotalWithholdingTax *TaxWithholdingSummary `json:"totalWithholdingTax,omitempty"`
	InvoiceTotal        InvoiceTotal           `json:"invoiceTotal"`
	DispatchInfos       []DispatchReference    `json:"dispatchInfos,omitempty"`
	OrderInfo           *OrderInfo             `json:"orderInfo,omitempty"`
	// IssuedAt defaults to the request's arrival time when omitted.
	IssuedAt          string               `json:"issuedAt,omitempty"`
	DeliveryInfo      *InvoiceDeliveryInfo `json:"deliveryInfo,omitempty"`
	BillingReference  *BillingReference    `json:"billingReference,omitempty"`
	BillingReferences []BillingReference   `json:"billingReferences,omitempty"`
	BankInfo          []BankInformation    `json:"bankInfo,omitempty"`
	// DeliveryTypeCode is only used for micro export invoices.
	DeliveryTypeCode    string               `json:"deliveryTypeCode,omitempty"`
	MarketplaceExpenses []MarketplaceExpense `json:"marketplaceExpenses,omitempty"`
	ChargeInfo          *ChargeInfo          `json:"chargeInfo,omitempty"`
	// TargetAlias picks a specific tag for recipients with more than one
	// registered e-invoice alias. createOutgoingEInvoice only.
	TargetAlias string       `json:"targetAlias,omitempty"`
	PaymentInfo *PaymentInfo `json:"paymentInfo,omitempty"`
	// PublicInvoicePaymentInfo and IntermediaryInfo: createOutgoingEInvoice only.
	PublicInvoicePaymentInfo *PublicInvoicePaymentInfo `json:"publicInvoicePaymentInfo,omitempty"`
	IntermediaryInfo         *IntermediaryInfo         `json:"intermediaryInfo,omitempty"`
}

// Invoice is the response shape returned by CreateOutgoingEInvoice /
// CreateEArchive and the object contained in SearchIncomingEInvoice results.
type Invoice struct {
	ID               int64  `json:"id"`
	AutoInvoiceID    bool   `json:"autoInvoiceId"`
	Currency         string `json:"currency"`
	LocalReferenceID string `json:"localReferenceId,omitempty"`
	// GibStatusCode is used for e-Fatura and e-İrsaliye documents.
	GibStatusCode int32  `json:"gibStatusCode,omitempty"`
	InvoiceUUID   string `json:"invoiceUuid"`
	InvoiceID     string `json:"invoiceId"`
	Prefix        string `json:"prefix"`
	Year          int32  `json:"year"`
	Rank          int32  `json:"rank"`
	UserID        int64  `json:"userId"`
	Source        Source `json:"source"`
	// Status is the document processing status; see the Status* constants.
	Status                   Status                   `json:"status"`
	GibStatus                GibStatus                `json:"gibStatus,omitempty"`
	TaxExcludedPrice         int64                    `json:"taxExcludedPrice"`
	TaxAmount                int64                    `json:"taxAmount"`
	DiscountAmount           int64                    `json:"discountAmount"`
	Price                    int64                    `json:"price,omitempty"`
	PayableAmount            int64                    `json:"payableAmount,omitempty"`
	TaxInclusiveAmount       int64                    `json:"taxInclusiveAmount,omitempty"`
	ReceiverName             string                   `json:"receiverName,omitempty"`
	ReceiverSurname          string                   `json:"receiverSurname,omitempty"`
	ReceiverTitle            string                   `json:"receiverTitle,omitempty"`
	ReceiverTaxID            string                   `json:"receiverTaxId,omitempty"`
	Scenario                 InvoiceType              `json:"scenario"`
	InvoiceTypeCode          InvoiceTypeCode          `json:"invoiceTypeCode"`
	XsltCode                 string                   `json:"xsltCode"`
	ExternalCancellationType ExternalCancellationType `json:"externalCancellationType,omitempty"`
	IssuedAt                 string                   `json:"issuedAt,omitempty"`
	CreatedAt                string                   `json:"createdAt"`
	LastUpdatedAt            string                   `json:"lastUpdatedAt"`
	// EnvelopeID, TargetAlias, ReplyNote, ReplyGibStatusCode and ReplyType
	// are only populated for createOutgoingEInvoice responses.
	EnvelopeID         string       `json:"envelopeId,omitempty"`
	TargetAlias        string       `json:"targetAlias,omitempty"`
	ReplyNote          string       `json:"replyNote,omitempty"`
	ReplyGibStatusCode int32        `json:"replyGibStatusCode,omitempty"`
	ReplyType          ResponseType `json:"replyType,omitempty"`
	GtbRefNo           string       `json:"gtbRefNo,omitempty"`
}

// InvoiceStatus is returned by GetOutgoingEInvoiceStatus / GetEArchiveStatus.
type InvoiceStatus struct {
	Status        Status    `json:"status"`
	GibStatus     GibStatus `json:"gibStatus,omitempty"`
	GibStatusCode int32     `json:"gibStatusCode,omitempty"`
	InvoiceUUID   string    `json:"invoiceUuid"`
}

// CreateOutgoingEInvoice creates a new e-Fatura.
// POST /api/invoice/documents/outgoing-einvoice
func (c *Client) CreateOutgoingEInvoice(ctx context.Context, req CreateInvoiceRequest) (*Invoice, error) {
	var out Invoice
	if _, _, err := c.do(ctx, http.MethodPost, "/api/invoice/documents/outgoing-einvoice", req, &out, authed(nil)); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateEArchive creates a new e-Arşiv invoice.
// POST /api/invoice/documents/earchive
func (c *Client) CreateEArchive(ctx context.Context, req CreateInvoiceRequest) (*Invoice, error) {
	var out Invoice
	if _, _, err := c.do(ctx, http.MethodPost, "/api/invoice/documents/earchive", req, &out, authed(nil)); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetOutgoingEInvoiceStatus queries an outgoing e-invoice's current status.
// GET /api/invoice/documents/outgoing-einvoice/status/{invoiceUuid}
func (c *Client) GetOutgoingEInvoiceStatus(ctx context.Context, invoiceUUID string) (*InvoiceStatus, error) {
	var out InvoiceStatus
	path := fmt.Sprintf("/api/invoice/documents/outgoing-einvoice/status/%s", invoiceUUID)
	if _, _, err := c.do(ctx, http.MethodGet, path, nil, &out, authed(nil)); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetEArchiveStatus queries an e-Arşiv invoice's current status.
// GET /api/invoice/documents/earchive/status/{invoiceUuid}
func (c *Client) GetEArchiveStatus(ctx context.Context, invoiceUUID string) (*InvoiceStatus, error) {
	var out InvoiceStatus
	path := fmt.Sprintf("/api/invoice/documents/earchive/status/%s", invoiceUUID)
	if _, _, err := c.do(ctx, http.MethodGet, path, nil, &out, authed(nil)); err != nil {
		return nil, err
	}
	return &out, nil
}

// CancelEArchiveRequest is the body for CancelEArchive.
type CancelEArchiveRequest struct {
	InvoiceUUID string `json:"invoiceUuid"`
	CompanyID   int64  `json:"companyId"`
}

// CancelEArchive cancels a previously created e-Arşiv invoice.
// POST /api/invoice/documents/earchive/cancel
func (c *Client) CancelEArchive(ctx context.Context, req CancelEArchiveRequest) error {
	_, _, err := c.do(ctx, http.MethodPost, "/api/invoice/documents/earchive/cancel", req, nil, authed(nil))
	return err
}

// ReSendOutgoingEInvoiceRequest is the body for ReSendOutgoingEInvoice.
type ReSendOutgoingEInvoiceRequest struct {
	InvoiceUUID string `json:"invoiceUuid"`
	// NewTargetAlias corrects the recipient tag for invoices GİB rejected
	// due to a wrong alias.
	NewTargetAlias string `json:"newTargetAlias,omitempty"`
	CompanyID      int64  `json:"companyId,omitempty"`
}

// ReSendOutgoingEInvoice re-sends an e-invoice that GİB rejected with an error.
// POST /api/invoice/documents/outgoing-einvoice/resend
func (c *Client) ReSendOutgoingEInvoice(ctx context.Context, req ReSendOutgoingEInvoiceRequest) error {
	_, _, err := c.do(ctx, http.MethodPost, "/api/invoice/documents/outgoing-einvoice/resend", req, nil, authed(nil))
	return err
}

// SentReply is returned by GetSentReply: the reply your recipient sent back
// for a commercial (ticari) e-invoice you issued.
type SentReply struct {
	UUID          string       `json:"uuid,omitempty"`
	GibStatus     int          `json:"gibStatus,omitempty"`
	EnvelopeID    string       `json:"envelopeId,omitempty"`
	InvoiceUUID   string       `json:"invoiceUuid,omitempty"`
	IssuedAt      string       `json:"issuedAt,omitempty"`
	ReceiverTaxID string       `json:"receiverTaxId,omitempty"`
	Note          string       `json:"note,omitempty"`
	ResponseType  ResponseType `json:"responseType,omitempty"`
	ReplyStatus   int          `json:"replyStatus,omitempty"`
}

// GetSentReply fetches the reply received for a commercial invoice you sent.
// GET /api/invoice/documents/sent-reply/{companyId}/{invoiceUuid}
func (c *Client) GetSentReply(ctx context.Context, companyID int64, invoiceUUID string) (*SentReply, error) {
	var out SentReply
	path := fmt.Sprintf("/api/invoice/documents/sent-reply/%d/%s", companyID, invoiceUUID)
	if _, _, err := c.do(ctx, http.MethodGet, path, nil, &out, authed(nil)); err != nil {
		return nil, err
	}
	return &out, nil
}

// ReceivedReply is returned by GetReceivedReply.
type ReceivedReply struct {
	UUID         string       `json:"uuid,omitempty"`
	EnvelopeID   string       `json:"envelopeId,omitempty"`
	InvoiceUUID  string       `json:"invoiceUuid,omitempty"`
	IssuedAt     string       `json:"issuedAt,omitempty"`
	SenderTaxID  string       `json:"senderTaxId,omitempty"`
	Note         string       `json:"note,omitempty"`
	ResponseType ResponseType `json:"responseType,omitempty"`
}

// GetReceivedReply fetches the reply you sent for an incoming commercial invoice.
// GET /api/invoice/documents/received-reply/{companyId}/{invoiceUuid}
func (c *Client) GetReceivedReply(ctx context.Context, companyID int64, invoiceUUID string) (*ReceivedReply, error) {
	var out ReceivedReply
	path := fmt.Sprintf("/api/invoice/documents/received-reply/%d/%s", companyID, invoiceUUID)
	if _, _, err := c.do(ctx, http.MethodGet, path, nil, &out, authed(nil)); err != nil {
		return nil, err
	}
	return &out, nil
}

// ReplyIncomingEInvoiceRequest is the body for ReplyIncomingEInvoice.
type ReplyIncomingEInvoiceRequest struct {
	InvoiceUUID  string       `json:"invoiceUuid"`
	ResponseType ResponseType `json:"responseType"`
	Note         string       `json:"note"`
	CompanyID    int64        `json:"companyId"`
}

// ReplyIncomingEInvoice answers an incoming (ticari) e-invoice.
// POST /api/invoice/documents/sent-reply
func (c *Client) ReplyIncomingEInvoice(ctx context.Context, req ReplyIncomingEInvoiceRequest) error {
	_, _, err := c.do(ctx, http.MethodPost, "/api/invoice/documents/sent-reply", req, nil, authed(nil))
	return err
}

// SearchIncomingEInvoiceRequest is the body for SearchIncomingEInvoice.
type SearchIncomingEInvoiceRequest struct {
	StartDate            string          `json:"startDate,omitempty"`
	EndDate              string          `json:"endDate,omitempty"`
	StartIssueDate       string          `json:"startIssueDate,omitempty"`
	EndIssueDate         string          `json:"endIssueDate,omitempty"`
	InvoiceUUID          string          `json:"invoiceUuid,omitempty"`
	InvoiceID            string          `json:"invoiceId,omitempty"`
	CompanyID            int64           `json:"companyId,omitempty"`
	Scenario             InvoiceType     `json:"scenario,omitempty"`
	InvoiceTypeCode      InvoiceTypeCode `json:"invoiceTypeCode,omitempty"`
	EnvelopeID           string          `json:"envelopeId,omitempty"`
	SenderTaxID          string          `json:"senderTaxId,omitempty"`
	ReceiverTaxID        string          `json:"receiverTaxId,omitempty"`
	Status               Status          `json:"status,omitempty"`
	MinTaxExcludedPrice  int64           `json:"minTaxExcludedPrice,omitempty"`
	MaxTaxExcludedPrice  int64           `json:"maxTaxExcludedPrice,omitempty"`
	MinTaxIncludedAmount int64           `json:"minTaxIncludedAmount,omitempty"`
	MaxTaxIncludedAmount int64           `json:"maxTaxIncludedAmount,omitempty"`
	MinPayableAmount     int64           `json:"minPayableAmount,omitempty"`
	MaxPayableAmount     int64           `json:"maxPayableAmount,omitempty"`
	Currency             string          `json:"currency,omitempty"`
	Pagination           *Pagination     `json:"pagination,omitempty"`
	SenderName           string          `json:"senderName,omitempty"`
	SenderSurname        string          `json:"senderSurname,omitempty"`
	SenderTitle          string          `json:"senderTitle,omitempty"`
	IsRead               *bool           `json:"isRead,omitempty"`
	GibStatusCode        int32           `json:"gibStatusCode,omitempty"`
}

// SearchIncomingEInvoice searches incoming e-invoices.
// POST /api/invoice/documents/incoming-einvoice/search
func (c *Client) SearchIncomingEInvoice(ctx context.Context, req SearchIncomingEInvoiceRequest) (*SearchResponse[Invoice], error) {
	var out SearchResponse[Invoice]
	if _, _, err := c.do(ctx, http.MethodPost, "/api/invoice/documents/incoming-einvoice/search", req, &out, authed(nil)); err != nil {
		return nil, err
	}
	return &out, nil
}

// FileUploadResult is the response shared by CreateOutgoingEInvoiceByFile
// and CreateEArchiveByFile: a subset of Invoice fields (the endpoints only
// document these).
type FileUploadResult struct {
	Currency                 string                   `json:"currency,omitempty"`
	LocalReferenceID         string                   `json:"localReferenceId,omitempty"`
	GibStatusCode            int32                    `json:"gibStatusCode,omitempty"`
	InvoiceUUID              string                   `json:"invoiceUuid,omitempty"`
	InvoiceID                string                   `json:"invoiceId,omitempty"`
	Prefix                   string                   `json:"prefix,omitempty"`
	UserID                   int64                    `json:"userId,omitempty"`
	Source                   Source                   `json:"source,omitempty"`
	Status                   Status                   `json:"status,omitempty"`
	GibStatus                GibStatus                `json:"gibStatus,omitempty"`
	TaxExcludedPrice         int64                    `json:"taxExcludedPrice,omitempty"`
	TaxAmount                int64                    `json:"taxAmount,omitempty"`
	DiscountAmount           int64                    `json:"discountAmount,omitempty"`
	Price                    int64                    `json:"price,omitempty"`
	PayableAmount            int64                    `json:"payableAmount,omitempty"`
	TaxInclusiveAmount       int64                    `json:"taxInclusiveAmount,omitempty"`
	ReceiverName             string                   `json:"receiverName,omitempty"`
	ReceiverSurname          string                   `json:"receiverSurname,omitempty"`
	ReceiverTitle            string                   `json:"receiverTitle,omitempty"`
	ReceiverTaxID            string                   `json:"receiverTaxId,omitempty"`
	Scenario                 InvoiceType              `json:"scenario,omitempty"`
	InvoiceTypeCode          InvoiceTypeCode          `json:"invoiceTypeCode,omitempty"`
	XsltCode                 string                   `json:"xsltCode,omitempty"`
	ExternalCancellationType ExternalCancellationType `json:"externalCancellationType,omitempty"`
	IssuedAt                 string                   `json:"issuedAt,omitempty"`
	CreatedAt                string                   `json:"createdAt,omitempty"`
	// EnvelopeID, TargetAlias etc. are only populated for the outgoing
	// e-invoice by-file endpoint.
	EnvelopeID         string       `json:"envelopeId,omitempty"`
	TargetAlias        string       `json:"targetAlias,omitempty"`
	ReplyNote          string       `json:"replyNote,omitempty"`
	ReplyGibStatusCode int32        `json:"replyGibStatusCode,omitempty"`
	ReplyType          ResponseType `json:"replyType,omitempty"`
}

// createByFile posts an XML invoice file plus optional additional
// information as multipart/form-data, shared by CreateOutgoingEInvoiceByFile
// and CreateEArchiveByFile.
func (c *Client) createByFile(ctx context.Context, path, filename string, file io.Reader, additionalInformation map[string]any) (*FileUploadResult, error) {
	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)

	part, err := w.CreateFormFile("invoiceFile", filename)
	if err != nil {
		return nil, fmt.Errorf("tyefaturam: create invoiceFile part: %w", err)
	}
	if _, err := io.Copy(part, file); err != nil {
		return nil, fmt.Errorf("tyefaturam: write invoiceFile part: %w", err)
	}

	if additionalInformation != nil {
		raw, err := json.Marshal(additionalInformation)
		if err != nil {
			return nil, fmt.Errorf("tyefaturam: encode additionalInformation: %w", err)
		}
		if err := w.WriteField("additionalInformation", string(raw)); err != nil {
			return nil, fmt.Errorf("tyefaturam: write additionalInformation field: %w", err)
		}
	}

	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("tyefaturam: close multipart writer: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Accept", "application/json")
	if c.accessToken != "" {
		value := c.accessToken
		if c.authScheme != "" {
			value = c.authScheme + " " + value
		}
		req.Header.Set(c.authHeader, value)
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("tyefaturam: POST %s: %w", path, err)
	}
	defer res.Body.Close()

	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("tyefaturam: POST %s: read response: %w", path, err)
	}
	if res.StatusCode >= 400 {
		return nil, &APIError{StatusCode: res.StatusCode, Body: raw, Path: path, Method: http.MethodPost}
	}

	var out FileUploadResult
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &out); err != nil {
			return nil, fmt.Errorf("tyefaturam: POST %s: decode response: %w", path, err)
		}
	}
	return &out, nil
}

// CreateOutgoingEInvoiceByFile creates an e-Fatura from a pre-built UBL XML file.
// POST /api/invoice/documents/outgoing-einvoice-by-file
func (c *Client) CreateOutgoingEInvoiceByFile(ctx context.Context, filename string, file io.Reader, additionalInformation map[string]any) (*FileUploadResult, error) {
	return c.createByFile(ctx, "/api/invoice/documents/outgoing-einvoice-by-file", filename, file, additionalInformation)
}

// CreateEArchiveByFile creates an e-Arşiv invoice from a pre-built UBL XML file.
// POST /api/invoice/documents/earchive-by-file
func (c *Client) CreateEArchiveByFile(ctx context.Context, filename string, file io.Reader, additionalInformation map[string]any) (*FileUploadResult, error) {
	return c.createByFile(ctx, "/api/invoice/documents/earchive-by-file", filename, file, additionalInformation)
}
