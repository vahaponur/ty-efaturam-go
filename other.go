package tyefaturam

import (
	"context"
	"fmt"
	"net/http"
)

// ApplicationStatus is returned by GetApplicationStatusByTaxId. The API
// documents ApplicationDetail only as "object[]" without listing its
// properties, so entries are left as generic maps.
type ApplicationStatus struct {
	ApplicationDetail []map[string]any `json:"applicationDetail,omitempty"`
	PartnerCustomerID int64            `json:"partnerCustomerId,omitempty"`
}

// GetApplicationStatusByTaxId looks up a taxpayer's product/service
// application status and partner customer ID using their VKN/TCKN.
// Only relevant for marketplace integrator (Pazaryeri Entegratörü) accounts.
// GET /api/invoice/partners/{partnerId}/application-status/by-tax-id/{taxId}
func (c *Client) GetApplicationStatusByTaxId(ctx context.Context, partnerID int64, taxID string) (*ApplicationStatus, error) {
	var out ApplicationStatus
	path := fmt.Sprintf("/api/invoice/partners/%d/application-status/by-tax-id/%s", partnerID, taxID)
	if _, _, err := c.do(ctx, http.MethodGet, path, nil, &out, authed(nil)); err != nil {
		return nil, err
	}
	return &out, nil
}

// RemainingCredit is returned by GetRemainingCreditByCustomerId.
type RemainingCredit struct {
	TaxID                 string                `json:"taxId,omitempty"`
	RemainingCredit       int64                 `json:"remainingCredit,omitempty"`
	RemainingCreditStatus RemainingCreditStatus `json:"remainingCreditStatus,omitempty"`
}

// GetRemainingCreditByCustomerId looks up how much invoicing credit
// (kontör) a partner customer has left. Only relevant for marketplace
// integrator (Pazaryeri Entegratörü) accounts.
// GET /api/invoice/partners/{partnerId}/credits/remaining/customers/{partnerCustomerId}
func (c *Client) GetRemainingCreditByCustomerId(ctx context.Context, partnerID, partnerCustomerID int64) (*RemainingCredit, error) {
	var out RemainingCredit
	path := fmt.Sprintf("/api/invoice/partners/%d/credits/remaining/customers/%d", partnerID, partnerCustomerID)
	if _, _, err := c.do(ctx, http.MethodGet, path, nil, &out, authed(nil)); err != nil {
		return nil, err
	}
	return &out, nil
}

// DocumentDownloadRequest is the shared body for
// GetPermanentDocumentDownloadUrl and GetTemporaryDocumentDownloadUrl.
type DocumentDownloadRequest struct {
	DocumentType  DocumentType  `json:"documentType"`
	FileExtension FileExtension `json:"fileExtension"`
	// DocumentUUID is the document's ettn (uuid).
	DocumentUUID string `json:"documentUuid,omitempty"`
	CompanyID    int64  `json:"companyId"`
	// Inline requests a preview-friendly URL. Only used by
	// GetTemporaryDocumentDownloadUrl.
	Inline bool `json:"inline,omitempty"`
	// Envelope must be true when the document being downloaded is an
	// envelope (zarf). Only used by GetTemporaryDocumentDownloadUrl.
	Envelope bool `json:"envelope,omitempty"`
}

// GetPermanentDocumentDownloadUrl requests a non-expiring download link for a document.
// POST /api/invoice/documents/download/permanent-url
func (c *Client) GetPermanentDocumentDownloadUrl(ctx context.Context, req DocumentDownloadRequest) (string, error) {
	return c.doText(ctx, http.MethodPost, "/api/invoice/documents/download/permanent-url", req, authed(nil))
}

// GetTemporaryDocumentDownloadUrl requests a short-lived download link for a document.
// POST /api/invoice/documents/download
func (c *Client) GetTemporaryDocumentDownloadUrl(ctx context.Context, req DocumentDownloadRequest) (string, error) {
	return c.doText(ctx, http.MethodPost, "/api/invoice/documents/download", req, authed(nil))
}
