package product

import (
	"encoding/json"
	"testing"
)

func TestUploadQuotaByCategoryResponseShapes(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		count int
	}{
		{"array", `{"total":{"limit":100,"usage":10,"quota_by_category":[{"category_id":1,"limit":20,"usage":3},{"category_id":2,"limit":30,"usage":4}]}}`, 2},
		{"object", `{"total":{"quota_by_category":{"category_id":1,"limit":20,"usage":3}}}`, 1},
		{"empty array", `{"total":{"quota_by_category":[]}}`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var response V4GetUploadQuotaResponse
			if err := json.Unmarshal([]byte(tc.input), &response); err != nil {
				t.Fatal(err)
			}
			if got := len(response.Total.QuotaByCategories); got != tc.count {
				t.Fatalf("got %d categories, want %d", got, tc.count)
			}
			if tc.count > 0 && response.Total.QuotaByCategory != response.Total.QuotaByCategories[0] {
				t.Fatal("legacy category field does not match the first category")
			}
			encoded, err := json.Marshal(response)
			if err != nil {
				t.Fatal(err)
			}
			var output map[string]interface{}
			if err := json.Unmarshal(encoded, &output); err != nil {
				t.Fatal(err)
			}
			total := output["total"].(map[string]interface{})
			if _, ok := total["quota_by_category"].([]interface{}); !ok {
				t.Fatalf("quota_by_category should serialize as array: %s", encoded)
			}
		})
	}
}

func TestUploadQuotaOperationLimitsResponseShapes(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		count int
	}{
		{"array", `{"operation_limits":[{"limit_type":"RATE_LIMIT_PER_MINUTE","limit":10}]}`, 1},
		{"object", `{"operation_limits":{"limit_type":"RATE_LIMIT_PER_MINUTE","limit":10}}`, 1},
		{"empty array", `{"operation_limits":[]}`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var response V4GetUploadQuotaResponse
			if err := json.Unmarshal([]byte(tc.input), &response); err != nil {
				t.Fatal(err)
			}
			if got := len(response.OperationLimitsList); got != tc.count {
				t.Fatalf("got %d operation limits, want %d", got, tc.count)
			}
			if tc.count > 0 && response.OperationLimits != response.OperationLimitsList[0] {
				t.Fatal("legacy operation limit field does not match the first limit")
			}
		})
	}
}

func TestUploadQuotaLegacyFieldsMarshal(t *testing.T) {
	response := V4GetUploadQuotaResponse{
		OperationLimits: V4GetUploadQuotaResponseOperationLimits{Limit: 10},
		Total: GetUploadQuotaResponseTotal{
			QuotaByCategory: V4GetUploadQuotaResponseTotalQuotaByCategory{CategoryID: 42, Limit: 20},
		},
	}
	data, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]interface{}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded["operation_limits"].([]interface{})) != 1 {
		t.Fatalf("legacy operation limit was lost: %s", data)
	}
	total := decoded["total"].(map[string]interface{})
	if len(total["quota_by_category"].([]interface{})) != 1 {
		t.Fatalf("legacy category limit was lost: %s", data)
	}
}
