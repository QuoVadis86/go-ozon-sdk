package beta

import (
	"context"

	"github.com/QuoVadis86/go-ozon-sdk/report"
)

// These aliases preserve the public beta types after Swagger moved the two
// finance operations into the report tag.
type (
	GetFinanceBalanceV1ResponseCashflows                   = report.GetFinanceBalanceV1ResponseCashflows
	GetFinanceBalanceV1ResponseReturns                     = report.GetFinanceBalanceV1ResponseReturns
	GetFinanceBalanceV1ResponseReturnsDetails              = report.GetFinanceBalanceV1ResponseReturnsDetails
	GetFinanceBalanceV1ResponseSales                       = report.GetFinanceBalanceV1ResponseSales
	GetFinanceBalanceV1ResponseSalesDetails                = report.GetFinanceBalanceV1ResponseSalesDetails
	GetFinanceBalanceV1ResponseService                     = report.GetFinanceBalanceV1ResponseService
	GetFinanceBalanceV1ResponseTotal                       = report.GetFinanceBalanceV1ResponseTotal
	V1CreateCompanyFinanceRealizationPostingReportRequest  = report.V1CreateCompanyFinanceRealizationPostingReportRequest
	V1CreateCompanyFinanceRealizationPostingReportResponse = report.V1CreateCompanyFinanceRealizationPostingReportResponse
	V1GetFinanceBalanceV1Request                           = report.V1GetFinanceBalanceV1Request
	V1GetFinanceBalanceV1Response                          = report.V1GetFinanceBalanceV1Response
	V1GetFinanceBalanceV1ResponseAccruedMoney              = report.V1GetFinanceBalanceV1ResponseAccruedMoney
	V1GetFinanceBalanceV1ResponseClosingBalanceMoney       = report.V1GetFinanceBalanceV1ResponseClosingBalanceMoney
	V1GetFinanceBalanceV1ResponseFeeMoney                  = report.V1GetFinanceBalanceV1ResponseFeeMoney
	V1GetFinanceBalanceV1ResponseOpeningBalanceMoney       = report.V1GetFinanceBalanceV1ResponseOpeningBalanceMoney
	V1GetFinanceBalanceV1ResponsePartnerMoney              = report.V1GetFinanceBalanceV1ResponsePartnerMoney
	V1GetFinanceBalanceV1ResponsePaymentsMoney             = report.V1GetFinanceBalanceV1ResponsePaymentsMoney
	V1GetFinanceBalanceV1ResponseReturnsMoney              = report.V1GetFinanceBalanceV1ResponseReturnsMoney
	V1GetFinanceBalanceV1ResponseRevenueMoney              = report.V1GetFinanceBalanceV1ResponseRevenueMoney
	V1GetFinanceBalanceV1ResponseSalesMoney                = report.V1GetFinanceBalanceV1ResponseSalesMoney
	V1GetFinanceBalanceV1ResponseServicesMoney             = report.V1GetFinanceBalanceV1ResponseServicesMoney
)

// GetFinanceBalanceV1 obtains the finance balance through the old beta entry.
//
// Deprecated: use report.Service.GetFinanceBalanceV1 instead.
func (s *Service) GetFinanceBalanceV1(ctx context.Context, req *V1GetFinanceBalanceV1Request) (*V1GetFinanceBalanceV1Response, error) {
	return (&report.Service{Client: s.Client}).GetFinanceBalanceV1(ctx, req)
}

// CreateCompanyFinanceRealizationPostingReport obtains the old sales report.
//
// Deprecated: use report.Service.ReportFinanceRealizationList instead; availability of the old endpoint remains unverified.
func (s *Service) CreateCompanyFinanceRealizationPostingReport(ctx context.Context, req *V1CreateCompanyFinanceRealizationPostingReportRequest) (*V1CreateCompanyFinanceRealizationPostingReportResponse, error) {
	return (&report.Service{Client: s.Client}).CreateCompanyFinanceRealizationPostingReport(ctx, req)
}
