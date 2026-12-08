package product

import (
	"bytes"
	"encoding/json"
)

// UploadQuotaByCategoryList accepts both the documented object and the array
// returned by Ozon for sellers with category-specific quotas.
type UploadQuotaByCategoryList []V4GetUploadQuotaResponseTotalQuotaByCategory

// UploadQuotaOperationLimitsList accepts either one documented object or the
// array returned by Ozon.
type UploadQuotaOperationLimitsList []V4GetUploadQuotaResponseOperationLimits

// UnmarshalJSON keeps the original single-item field available to SDK callers.
func (response *V4GetUploadQuotaResponse) UnmarshalJSON(data []byte) error {
	type plain V4GetUploadQuotaResponse
	var decoded plain
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*response = V4GetUploadQuotaResponse(decoded)
	if len(response.OperationLimitsList) > 0 {
		response.OperationLimits = response.OperationLimitsList[0]
	}
	return nil
}

func (response V4GetUploadQuotaResponse) MarshalJSON() ([]byte, error) {
	type plain V4GetUploadQuotaResponse
	if response.OperationLimitsList == nil && response.OperationLimits != (V4GetUploadQuotaResponseOperationLimits{}) {
		response.OperationLimitsList = UploadQuotaOperationLimitsList{response.OperationLimits}
	}
	return json.Marshal(plain(response))
}

// UnmarshalJSON keeps the original single-category field available to SDK callers.
func (total *GetUploadQuotaResponseTotal) UnmarshalJSON(data []byte) error {
	type plain GetUploadQuotaResponseTotal
	var decoded plain
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*total = GetUploadQuotaResponseTotal(decoded)
	if len(total.QuotaByCategories) > 0 {
		total.QuotaByCategory = total.QuotaByCategories[0]
	}
	return nil
}

func (total GetUploadQuotaResponseTotal) MarshalJSON() ([]byte, error) {
	type plain GetUploadQuotaResponseTotal
	if total.QuotaByCategories == nil && total.QuotaByCategory != (V4GetUploadQuotaResponseTotalQuotaByCategory{}) {
		total.QuotaByCategories = UploadQuotaByCategoryList{total.QuotaByCategory}
	}
	return json.Marshal(plain(total))
}

func (list *UploadQuotaOperationLimitsList) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var item V4GetUploadQuotaResponseOperationLimits
		if err := json.Unmarshal(trimmed, &item); err != nil {
			return err
		}
		*list = UploadQuotaOperationLimitsList{item}
		return nil
	}
	var items []V4GetUploadQuotaResponseOperationLimits
	if err := json.Unmarshal(trimmed, &items); err != nil {
		return err
	}
	*list = items
	return nil
}

func (list *UploadQuotaByCategoryList) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var item V4GetUploadQuotaResponseTotalQuotaByCategory
		if err := json.Unmarshal(trimmed, &item); err != nil {
			return err
		}
		*list = UploadQuotaByCategoryList{item}
		return nil
	}
	var items []V4GetUploadQuotaResponseTotalQuotaByCategory
	if err := json.Unmarshal(trimmed, &items); err != nil {
		return err
	}
	*list = items
	return nil
}
