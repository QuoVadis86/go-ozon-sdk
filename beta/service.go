package beta

import (
	"context"
	"github.com/QuoVadis86/go-ozon-sdk/transport"
)

type Service struct{ Client *transport.Client }

// 管理按数量折扣
func (s *Service) SetProductStairwayDiscountByQuantity(ctx context.Context, req *V1SetProductStairwayDiscountByQuantityRequest) (*V1SetProductStairwayDiscountByQuantityResponse, error) {
	var resp V1SetProductStairwayDiscountByQuantityResponse
	err := s.Client.Post(ctx, "/v1/product/stairway-discount/by-quantity/set", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// 获取FBS和rFBS仓库库存信息
func (s *Service) ProductInfoWarehouseStocks(ctx context.Context, req *V1ProductInfoWarehouseStocksRequest) (*V1ProductInfoWarehouseStocksResponse, error) {
	var resp V1ProductInfoWarehouseStocksResponse
	err := s.Client.Post(ctx, "/v1/product/info/warehouse/stocks", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// 获取按数量折扣信息
func (s *Service) GetProductStairwayDiscountByQuantity(ctx context.Context, req *V1GetProductStairwayDiscountByQuantityRequest) (*V1GetProductStairwayDiscountByQuantityResponse, error) {
	var resp V1GetProductStairwayDiscountByQuantityResponse
	err := s.Client.Post(ctx, "/v1/product/stairway-discount/by-quantity/get", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// 获取用于确定商品类目的提示
func (s *Service) DescriptionCategoryTips(ctx context.Context, req *V1DescriptionCategoryTipsRequest) (*V1DescriptionCategoryTipsResponse, error) {
	var resp V1DescriptionCategoryTipsResponse
	err := s.Client.Post(ctx, "/v1/description-category/tips", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// 将订单拆分为不带备货的货件
func (s *Service) FbsSplit(ctx context.Context) (*V1PostingFbsSplitResponse, error) {
	var resp V1PostingFbsSplitResponse
	err := s.Client.Post(ctx, "/v1/posting/fbs/split", nil, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// 获取商品可见性信息
func (s *Service) ProductVisibilityInfo(ctx context.Context, req *V1ProductVisibilityInfoRequest) (*V1ProductVisibilityInfoResponse, error) {
	var resp V1ProductVisibilityInfoResponse
	err := s.Client.Post(ctx, "/v1/product/visibility/info", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// 获取某日应计项目
func (s *Service) GetFinanceAccrualByDay(ctx context.Context, req *V1GetFinanceAccrualByDayRequest) (*V1GetFinanceAccrualByDayResponse, error) {
	var resp V1GetFinanceAccrualByDayResponse
	err := s.Client.Post(ctx, "/v1/finance/accrual/by-day", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// 获取应计项目参考信息
func (s *Service) GetFinanceAccrualTypes(ctx context.Context) (*V1GetFinanceAccrualTypesResponse, error) {
	var resp V1GetFinanceAccrualTypesResponse
	err := s.Client.Post(ctx, "/v1/finance/accrual/types", nil, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// 获取折扣申请列表
func (s *Service) GetDiscountTaskListV2(ctx context.Context, req *V2GetDiscountTaskListV2Request) (*V2GetDiscountTaskListV2Response, error) {
	var resp V2GetDiscountTaskListV2Response
	err := s.Client.Post(ctx, "/v2/actions/discounts-task/list", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// 获取按货件统计的应计项目
func (s *Service) GetFinanceAccrualPostings(ctx context.Context, req *V1GetFinanceAccrualPostingsRequest) (*V1GetFinanceAccrualPostingsResponse, error) {
	var resp V1GetFinanceAccrualPostingsResponse
	err := s.Client.Post(ctx, "/v1/finance/accrual/postings", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// 新增了用于设置商品在Ozon和Ozon Select橱窗可见性的Beta方法。
func (s *Service) ProductVisibilitySet(ctx context.Context, req *V1ProductVisibilitySetRequest) (*V1ProductVisibilitySetResponse, error) {
	var resp V1ProductVisibilitySetResponse
	err := s.Client.Post(ctx, "/v1/product/visibility/set", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// 按标识符获取货件信息
func (s *Service) GetFbpPosting(ctx context.Context, req *PostingV1GetFbpPostingRequest) (*PostingV1GetFbpPostingResponse, error) {
	var resp PostingV1GetFbpPostingResponse
	err := s.Client.Post(ctx, "/v1/posting/fbp/get", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// 通过标签上的条形码获取退货箱信息
func (s *Service) BoxGetByBarcode(ctx context.Context, req *ReturnV1BoxGetByBarcodeRequest) (*ReturnV1BoxGetByBarcodeResponse, error) {
	var resp ReturnV1BoxGetByBarcodeResponse
	err := s.Client.Post(ctx, "/v1/return/box/get-by-barcode", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// 获取依赖特征
func (s *Service) DescriptionCategoryDependentAttributes(ctx context.Context, req *DescriptionV1DescriptionCategoryDependentAttributesRequest) (*DescriptionV1DescriptionCategoryDependentAttributesResponse, error) {
	var resp DescriptionV1DescriptionCategoryDependentAttributesResponse
	err := s.Client.Post(ctx, "/v1/description-category/dependent-attributes", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// 获取子特征的可能值
func (s *Service) DescriptionCategoryDependentAttributesValues(ctx context.Context, req *DescriptionV1DescriptionCategoryDependentAttributesValuesRequest) (*DescriptionV1DescriptionCategoryDependentAttributesValuesResponse, error) {
	var resp DescriptionV1DescriptionCategoryDependentAttributesValuesResponse
	err := s.Client.Post(ctx, "/v1/description-category/dependent-attributes/values", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// 根据编号获取按订单商品销售报告的标识符
func (s *Service) CreateFinanceRealizationNumberPostingReport(ctx context.Context, req *V1CreateFinanceRealizationNumberPostingReportRequest) (*V1CreateFinanceRealizationNumberPostingReportResponse, error) {
	var resp V1CreateFinanceRealizationNumberPostingReportResponse
	err := s.Client.Post(ctx, "/v1/report/finance/realization/number/posting/create", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// 根据编号获取商品销售报告的标识符
func (s *Service) CreateFinanceRealizationNumberReport(ctx context.Context, req *V1CreateFinanceRealizationNumberReportRequest) (*V1CreateFinanceRealizationNumberReportResponse, error) {
	var resp V1CreateFinanceRealizationNumberReportResponse
	err := s.Client.Post(ctx, "/v1/report/finance/realization/number/create", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// 获取商品销售报告编号列表
func (s *Service) ReportFinanceRealizationList(ctx context.Context, req *V1ReportFinanceRealizationListRequest) (*V1ReportFinanceRealizationListResponse, error) {
	var resp V1ReportFinanceRealizationListResponse
	err := s.Client.Post(ctx, "/v1/report/finance/realization/list", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
