//
//
// File generated from our OpenAPI spec
//
//

package stripe

import (
	"context"
	"net/http"

	"github.com/stripe/stripe-go/v87/form"
)

// v1TaxCertificateService is used to invoke /v1/tax/certificates APIs.
type v1TaxCertificateService struct {
	B   Backend
	Key string
}

// Creates a Tax Certificate associated with a tax exemption. Before creating the certificate, [upload a file](https://docs.stripe.com/api/files/create) with purpose tax_certificate. A tax exemption can have at most one certificate with deleted set to false. Creating another certificate returns a tax_exemption_already_has_certificate error. To replace a certificate, upload the new file, delete the existing certificate, then create a new certificate. If creation fails after deletion, the exemption has no certificate until a create succeeds. Removing or replacing a certificate doesn't change the exemption or its tax treatment.
func (c v1TaxCertificateService) Create(ctx context.Context, params *TaxCertificateCreateParams) (*TaxCertificate, error) {
	if params == nil {
		params = &TaxCertificateCreateParams{}
	}
	params.Context = ctx
	certificate := &TaxCertificate{}
	err := c.B.Call(
		http.MethodPost, "/v1/tax/certificates", c.Key, params, certificate)
	return certificate, err
}

// Retrieves a Tax Certificate. Deleted certificates remain retrievable with all their fields and deleted set to true.
func (c v1TaxCertificateService) Retrieve(ctx context.Context, id string, params *TaxCertificateRetrieveParams) (*TaxCertificate, error) {
	if params == nil {
		params = &TaxCertificateRetrieveParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/tax/certificates/%s", id)
	certificate := &TaxCertificate{}
	err := c.B.Call(http.MethodGet, path, c.Key, params, certificate)
	return certificate, err
}

// Deletes a Tax Certificate without deleting its uploaded file. You can reuse the file to create another certificate, and you can still retrieve the deleted certificate.
func (c v1TaxCertificateService) Delete(ctx context.Context, id string, params *TaxCertificateDeleteParams) (*TaxCertificate, error) {
	if params == nil {
		params = &TaxCertificateDeleteParams{}
	}
	params.Context = ctx
	path := FormatURLPath("/v1/tax/certificates/%s", id)
	certificate := &TaxCertificate{}
	err := c.B.Call(http.MethodDelete, path, c.Key, params, certificate)
	return certificate, err
}

// Lists a tax exemption's certificates, ordered from newest to oldest. The list excludes deleted certificates. The paginated list contains zero or one certificate.
func (c v1TaxCertificateService) List(ctx context.Context, listParams *TaxCertificateListParams) *V1List[*TaxCertificate] {
	if listParams == nil {
		listParams = &TaxCertificateListParams{}
	}
	listParams.Context = ctx
	return newV1List(ctx, listParams, func(ctx context.Context, p *Params, b *form.Values) (*v1Page[*TaxCertificate], error) {
		list := &v1Page[*TaxCertificate]{}
		if p == nil {
			p = &Params{}
		}
		p.Context = ctx
		err := c.B.CallRaw(http.MethodGet, "/v1/tax/certificates", c.Key, []byte(b.Encode()), p, list)
		return list, err
	})
}
