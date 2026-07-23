package tyefaturam

import (
	"context"
	"fmt"
	"net/http"
)

// Carrier describes the shipping company on a despatch advice.
type Carrier struct {
	TaxID       string `json:"taxId,omitempty"`
	CompanyName string `json:"companyName,omitempty"`
	City        string `json:"city,omitempty"`
	District    string `json:"district,omitempty"`
}

// DriverInfo describes a driver transporting the goods.
type DriverInfo struct {
	DriverName          string `json:"driverName,omitempty"`
	DriverSurname       string `json:"driverSurname,omitempty"`
	DriverPhone         string `json:"driverPhone,omitempty"`
	DriverNationalityID string `json:"driverNationalityID,omitempty"`
}

// ShipmentInfo is the despatch advice's shipmentInfo object.
type ShipmentInfo struct {
	Carrier     *Carrier     `json:"carrier,omitempty"`
	DriverInfos []DriverInfo `json:"driverInfos,omitempty"`
	PlateNo     string       `json:"plateNo,omitempty"`
	TrailerNos  []string     `json:"trailerNos,omitempty"`
}

// DespatchDeliveryInfo is the despatch advice's deliveryInfo object,
// describing the delivery address (distinct from InvoiceDeliveryInfo).
type DespatchDeliveryInfo struct {
	Country    string `json:"country,omitempty"`
	City       string `json:"city,omitempty"`
	District   string `json:"district,omitempty"`
	Address    string `json:"address,omitempty"`
	PostalCode string `json:"postalCode,omitempty"`
}

// DespatchInfo is the despatch advice's own despatchInfo object.
type DespatchInfo struct {
	DespatchType     InvoiceType     `json:"despatchType,omitempty"`
	DespatchTypeCode InvoiceTypeCode `json:"despatchTypeCode,omitempty"`
	DespatchID       string          `json:"despatchId,omitempty"`
	DespatchUUID     string          `json:"despatchUuid,omitempty"`
}

// DespatchLine is a single desPatchLines[] item.
type DespatchLine struct {
	UnitCode        string   `json:"unitCode"`
	Quantity        float64  `json:"quantity"`
	TotalAmount     int64    `json:"totalAmount"`
	ItemName        string   `json:"itemName"`
	Notes           []string `json:"notes,omitempty"`
	Description     string   `json:"description,omitempty"`
	ItemID          string   `json:"itemId,omitempty"`
	UnitPriceAmount int64    `json:"unitPriceAmount,omitempty"`
}

// AddDocRef is an item of the despatch advice's addDocRefs array.
type AddDocRef struct {
	ID    string `json:"id,omitempty"`
	Value string `json:"value,omitempty"`
}

// CreateDespatchAdviceRequest is the body for CreateDespatchAdvice.
// POST /api/invoice/documents/outgoing-despatch-advice
type CreateDespatchAdviceRequest struct {
	// AutoInvoiceID defaults to true server-side when omitted.
	AutoInvoiceID    bool                  `json:"autoInvoiceId"`
	XsltCode         string                `json:"xsltCode,omitempty"`
	CompanyID        int64                 `json:"companyId"`
	LocalReferenceID string                `json:"localReferenceId,omitempty"`
	Prefix           string                `json:"prefix,omitempty"`
	TargetAlias      string                `json:"targetAlias,omitempty"`
	TotalPrice       int32                 `json:"totalPrice"`
	DespatchedAt     string                `json:"despatchedAt"`
	UserID           int64                 `json:"userId"`
	Source           Source                `json:"source"`
	Notes            []string              `json:"notes,omitempty"`
	OrderInfos       []OrderInfo           `json:"orderInfos,omitempty"`
	CurrencyInfo     *CurrencyInfo         `json:"currencyInfo,omitempty"`
	RecipientInfo    RecipientInfo         `json:"recipientInfo"`
	ShipmentInfo     *ShipmentInfo         `json:"shipmentInfo,omitempty"`
	DeliveryInfo     *DespatchDeliveryInfo `json:"deliveryInfo,omitempty"`
	DespatchInfo     DespatchInfo          `json:"despatchInfo"`
	DesPatchLines    []DespatchLine        `json:"desPatchLines,omitempty"`
	IssuedAt         string                `json:"issuedAt,omitempty"`
	AddDocRefs       []AddDocRef           `json:"addDocRefs,omitempty"`
}

// DespatchAdvice is the response returned by CreateDespatchAdvice and the
// object contained in SearchIncomingDespatchAdvice results.
type DespatchAdvice struct {
	ID               int64           `json:"id"`
	AutoInvoiceID    bool            `json:"autoInvoiceId"`
	Currency         string          `json:"currency"`
	LocalReferenceID string          `json:"localReferenceId,omitempty"`
	GibStatusCode    int32           `json:"gibStatusCode,omitempty"`
	Status           Status          `json:"status"`
	DespatchUUID     string          `json:"despatchUuid,omitempty"`
	EnvelopeID       string          `json:"envelopeId,omitempty"`
	TargetAlias      string          `json:"targetAlias,omitempty"`
	DespatchID       string          `json:"despatchId,omitempty"`
	Prefix           string          `json:"prefix"`
	Year             int32           `json:"year"`
	Rank             int32           `json:"rank"`
	UserID           int64           `json:"userId"`
	Source           Source          `json:"source"`
	Price            int64           `json:"price"`
	ReceiverName     string          `json:"receiverName,omitempty"`
	ReceiverSurname  string          `json:"receiverSurname,omitempty"`
	ReceiverTitle    string          `json:"receiverTitle,omitempty"`
	ReceiverTaxID    string          `json:"receiverTaxId,omitempty"`
	Scenario         InvoiceType     `json:"scenario"`
	DespatchTypeCode InvoiceTypeCode `json:"despatchTypeCode"`
	XsltCode         string          `json:"xsltCode"`
	IssuedAt         string          `json:"issuedAt,omitempty"`
	CreatedAt        string          `json:"createdAt"`
	LastUpdatedAt    string          `json:"lastUpdatedAt"`
}

// DespatchAdviceStatus is returned by GetOutgoingDespatchAdviceStatus.
type DespatchAdviceStatus struct {
	Status             Status `json:"status"`
	GibStatusCode      int32  `json:"gibStatusCode,omitempty"`
	DespatchAdviceUUID string `json:"despatchAdviceUuid"`
}

// CreateDespatchAdvice creates a new e-İrsaliye.
// POST /api/invoice/documents/outgoing-despatch-advice
func (c *Client) CreateDespatchAdvice(ctx context.Context, req CreateDespatchAdviceRequest) (*DespatchAdvice, error) {
	var out DespatchAdvice
	if _, _, err := c.do(ctx, http.MethodPost, "/api/invoice/documents/outgoing-despatch-advice", req, &out, authed(nil)); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetOutgoingDespatchAdviceStatus queries a despatch advice's current status.
// GET /api/invoice/documents/outgoing-despatch-advice/status/{despatchUuid}
func (c *Client) GetOutgoingDespatchAdviceStatus(ctx context.Context, despatchUUID string) (*DespatchAdviceStatus, error) {
	var out DespatchAdviceStatus
	path := fmt.Sprintf("/api/invoice/documents/outgoing-despatch-advice/status/%s", despatchUUID)
	if _, _, err := c.do(ctx, http.MethodGet, path, nil, &out, authed(nil)); err != nil {
		return nil, err
	}
	return &out, nil
}

// DespatchReplyLine is an item of ReplyIncomingDespatchAdviceRequest.DespatchReplyLines.
type DespatchReplyLine struct {
	LineID             int64   `json:"lineId,omitempty"`
	ItemName           string  `json:"itemName,omitempty"`
	ItemID             string  `json:"itemId,omitempty"`
	RejectedQuantity   float64 `json:"rejectedQuantity,omitempty"`
	RejectedUnitCode   string  `json:"rejectedUnitCode,omitempty"`
	RejectReason       string  `json:"rejectReason,omitempty"`
	ShortQuantity      float64 `json:"shortQuantity,omitempty"`
	ShortUnitCode      string  `json:"shortUnitCode,omitempty"`
	OversupplyQuantity float64 `json:"oversupplyQuantity,omitempty"`
	OversupplyUnitCode string  `json:"oversupplyUnitCode,omitempty"`
	ReceivedQuantity   float64 `json:"receivedQuantity,omitempty"`
	ReceivedUnitCode   string  `json:"receivedUnitCode,omitempty"`
	Description        string  `json:"description,omitempty"`
}

// ReplyIncomingDespatchAdviceRequest is the body for ReplyIncomingDespatchAdvice.
type ReplyIncomingDespatchAdviceRequest struct {
	DespatchUUID       string               `json:"despatchUuid"`
	ResponseType       DespatchResponseType `json:"responseType"`
	Note               string               `json:"note,omitempty"`
	CompanyID          int64                `json:"companyId"`
	DespatchReplyLines []DespatchReplyLine  `json:"despatchReplyLines"`
	XsltCode           string               `json:"xsltCode,omitempty"`
	Source             Source               `json:"source"`
}

// ReplyIncomingDespatchAdvice answers an incoming despatch advice.
// POST /api/invoice/documents/despatch-advice/sent-reply
func (c *Client) ReplyIncomingDespatchAdvice(ctx context.Context, req ReplyIncomingDespatchAdviceRequest) error {
	_, _, err := c.do(ctx, http.MethodPost, "/api/invoice/documents/despatch-advice/sent-reply", req, nil, authed(nil))
	return err
}

// SearchIncomingDespatchAdviceRequest is the body for SearchIncomingDespatchAdvice.
type SearchIncomingDespatchAdviceRequest struct {
	StartDate         string          `json:"startDate,omitempty"`
	EndDate           string          `json:"endDate,omitempty"`
	StartIssueDate    string          `json:"startIssueDate,omitempty"`
	EndIssueDate      string          `json:"endIssueDate,omitempty"`
	StartDespatchDate string          `json:"startDespatchDate,omitempty"`
	EndDespatchDate   string          `json:"endDespatchDate,omitempty"`
	DespatchUUID      string          `json:"despatchUuid,omitempty"`
	DespatchID        string          `json:"despatchId,omitempty"`
	CompanyID         int64           `json:"companyId"`
	Scenario          InvoiceType     `json:"scenario,omitempty"`
	DespatchTypeCode  InvoiceTypeCode `json:"despatchTypeCode,omitempty"`
	EnvelopeID        string          `json:"envelopeId,omitempty"`
	SenderTaxID       string          `json:"senderTaxId,omitempty"`
	ReceiverTaxID     string          `json:"receiverTaxId,omitempty"`
	GibStatusCode     int32           `json:"gibStatusCode,omitempty"`
	Status            Status          `json:"status,omitempty"`
	SenderName        string          `json:"senderName,omitempty"`
	SenderSurname     string          `json:"senderSurname,omitempty"`
	SenderTitle       string          `json:"senderTitle,omitempty"`
	Pagination        *Pagination     `json:"pagination,omitempty"`
}

// SearchIncomingDespatchAdvice searches incoming despatch advices.
// POST /api/invoice/documents/incoming-despatch-advice/search
func (c *Client) SearchIncomingDespatchAdvice(ctx context.Context, req SearchIncomingDespatchAdviceRequest) (*SearchResponse[DespatchAdvice], error) {
	var out SearchResponse[DespatchAdvice]
	if _, _, err := c.do(ctx, http.MethodPost, "/api/invoice/documents/incoming-despatch-advice/search", req, &out, authed(nil)); err != nil {
		return nil, err
	}
	return &out, nil
}
