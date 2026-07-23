package tyefaturam

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// Taxpayer is a single entry of GetTaxPayersByTaxId's result.
type Taxpayer struct {
	TaxID             string    `json:"taxId"`
	Alias             string    `json:"alias"`
	Title             string    `json:"title"`
	GibUserType       string    `json:"gibUserType"`
	SourceFile        string    `json:"sourceFile"`
	CreatedAt         string    `json:"createdAt"`
	DeletedAt         string    `json:"deletedAt,omitempty"`
	AliasCreationTime string    `json:"aliasCreationTime"`
	FirstCreationTime string    `json:"firstCreationTime,omitempty"`
	PostBoxType       string    `json:"postBoxType"`
	AliasType         AliasType `json:"aliasType"`
}

// GetAllTaxpayersDownloadUrl requests a download link for the full,
// zipped e-invoice taxpayer (mükellef) list.
// GET /api/invoice/taxpayers/download
func (c *Client) GetAllTaxpayersDownloadUrl(ctx context.Context) (string, error) {
	return c.doText(ctx, http.MethodGet, "/api/invoice/taxpayers/download", nil, authed(nil))
}

// GetTaxPayersByTaxId looks up e-invoice taxpayer registration(s) for a VKN/TCKN.
// Set showDeleted to also include previously deleted alias records.
// GET /api/invoice/taxpayers/{taxId}
func (c *Client) GetTaxPayersByTaxId(ctx context.Context, taxID string, showDeleted bool) ([]Taxpayer, error) {
	var out []Taxpayer
	path := fmt.Sprintf("/api/invoice/taxpayers/%s", url.PathEscape(taxID))
	q := url.Values{}
	if showDeleted {
		q.Set("showDeleted", "true")
	}
	if _, _, err := c.do(ctx, http.MethodGet, path, nil, &out, authed(q)); err != nil {
		return nil, err
	}
	return out, nil
}
