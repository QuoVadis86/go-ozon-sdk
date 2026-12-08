package beta

import (
	"context"

	"github.com/QuoVadis86/go-ozon-sdk/fbs"
)

// These operations moved from BetaMethod to FBS in an earlier Swagger refresh.
// Keep their original beta types and methods available to existing callers.
type (
	CheckStatus                                                      = fbs.CheckStatus
	Exemplar                                                         = fbs.Exemplar
	ExemplarMark                                                     = fbs.ExemplarMark
	ExemplarsMarks                                                   = fbs.ExemplarsMarks
	MarkType                                                         = fbs.MarkType
	PostingProductExemplarCreateOrGetV6ResponseProduct               = fbs.PostingProductExemplarCreateOrGetV6ResponseProduct
	PostingProductExemplarSetV6RequestExemplars                      = fbs.PostingProductExemplarSetV6RequestExemplars
	PostingProductExemplarSetV6RequestProducts                       = fbs.PostingProductExemplarSetV6RequestProducts
	V1FbsPostingProductExemplarUpdateRequest                         = fbs.V1FbsPostingProductExemplarUpdateRequest
	V5FbsPostingProductExemplarStatusV5Request                       = fbs.V5FbsPostingProductExemplarStatusV5Request
	V5FbsPostingProductExemplarStatusV5Response                      = fbs.V5FbsPostingProductExemplarStatusV5Response
	V5FbsPostingProductExemplarStatusV5ResponseProduct               = fbs.V5FbsPostingProductExemplarStatusV5ResponseProduct
	V5FbsPostingProductExemplarStatusV5ResponseProductExemplar       = fbs.V5FbsPostingProductExemplarStatusV5ResponseProductExemplar
	V5FbsPostingProductExemplarStatusV5ResponseProductExemplarMark   = fbs.V5FbsPostingProductExemplarStatusV5ResponseProductExemplarMark
	V5FbsPostingProductExemplarValidateV5Request                     = fbs.V5FbsPostingProductExemplarValidateV5Request
	V5FbsPostingProductExemplarValidateV5RequestProduct              = fbs.V5FbsPostingProductExemplarValidateV5RequestProduct
	V5FbsPostingProductExemplarValidateV5RequestProductExemplar      = fbs.V5FbsPostingProductExemplarValidateV5RequestProductExemplar
	V5FbsPostingProductExemplarValidateV5RequestProductExemplarMark  = fbs.V5FbsPostingProductExemplarValidateV5RequestProductExemplarMark
	V5FbsPostingProductExemplarValidateV5Response                    = fbs.V5FbsPostingProductExemplarValidateV5Response
	V5FbsPostingProductExemplarValidateV5ResponseProduct             = fbs.V5FbsPostingProductExemplarValidateV5ResponseProduct
	V5FbsPostingProductExemplarValidateV5ResponseProductExemplar     = fbs.V5FbsPostingProductExemplarValidateV5ResponseProductExemplar
	V5FbsPostingProductExemplarValidateV5ResponseProductExemplarMark = fbs.V5FbsPostingProductExemplarValidateV5ResponseProductExemplarMark
	V6FbsPostingProductExemplarCreateOrGetV6Request                  = fbs.V6FbsPostingProductExemplarCreateOrGetV6Request
	V6FbsPostingProductExemplarCreateOrGetV6Response                 = fbs.V6FbsPostingProductExemplarCreateOrGetV6Response
	V6FbsPostingProductExemplarSetV6Request                          = fbs.V6FbsPostingProductExemplarSetV6Request
)

const (
	CheckStatusProcessing = fbs.CheckStatusProcessing
	CheckStatusFailed     = fbs.CheckStatusFailed
	CheckStatusPassed     = fbs.CheckStatusPassed
	MarkTypeMandatoryMark = fbs.MarkTypeMandatoryMark
	MarkTypeJwUin         = fbs.MarkTypeJwUin
	MarkTypeImei          = fbs.MarkTypeImei
)

// FbsPostingProductExemplarCreateOrGetV6 creates or gets exemplars.
//
// Deprecated: use fbs.Service.FbsPostingProductExemplarCreateOrGetV6 instead.
func (s *Service) FbsPostingProductExemplarCreateOrGetV6(ctx context.Context, req *V6FbsPostingProductExemplarCreateOrGetV6Request) (*V6FbsPostingProductExemplarCreateOrGetV6Response, error) {
	return (&fbs.Service{Client: s.Client}).FbsPostingProductExemplarCreateOrGetV6(ctx, req)
}

// FbsPostingProductExemplarSetV6 sets exemplar marks.
//
// Deprecated: use fbs.Service.FbsPostingProductExemplarSetV6 instead.
func (s *Service) FbsPostingProductExemplarSetV6(ctx context.Context, req *V6FbsPostingProductExemplarSetV6Request) error {
	return (&fbs.Service{Client: s.Client}).FbsPostingProductExemplarSetV6(ctx, req)
}

// FbsPostingProductExemplarStatusV5 gets exemplar validation status.
//
// Deprecated: use fbs.Service.FbsPostingProductExemplarStatusV5 instead.
func (s *Service) FbsPostingProductExemplarStatusV5(ctx context.Context, req *V5FbsPostingProductExemplarStatusV5Request) (*V5FbsPostingProductExemplarStatusV5Response, error) {
	return (&fbs.Service{Client: s.Client}).FbsPostingProductExemplarStatusV5(ctx, req)
}

// FbsPostingProductExemplarUpdate updates exemplar marks.
//
// Deprecated: use fbs.Service.FbsPostingProductExemplarUpdate instead.
func (s *Service) FbsPostingProductExemplarUpdate(ctx context.Context, req *V1FbsPostingProductExemplarUpdateRequest) error {
	return (&fbs.Service{Client: s.Client}).FbsPostingProductExemplarUpdate(ctx, req)
}

// FbsPostingProductExemplarValidateV5 validates exemplar marks.
//
// Deprecated: use fbs.Service.FbsPostingProductExemplarValidateV5 instead.
func (s *Service) FbsPostingProductExemplarValidateV5(ctx context.Context, req *V5FbsPostingProductExemplarValidateV5Request) (*V5FbsPostingProductExemplarValidateV5Response, error) {
	return (&fbs.Service{Client: s.Client}).FbsPostingProductExemplarValidateV5(ctx, req)
}
