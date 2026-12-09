package prices

import (
	"encoding/json"
	"testing"
)

func TestGetProductInfoStocksResponseStockType(t *testing.T) {
	var response V4GetProductInfoStocksResponse
	if err := json.Unmarshal([]byte(`{"items":[{"stocks":[{"type":"fbs","present":3}]}]}`), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Items) != 1 || len(response.Items[0].Stocks) != 1 {
		t.Fatalf("unexpected stock response: %+v", response)
	}
	if got := response.Items[0].Stocks[0].Type; got != TypeFbs {
		t.Fatalf("stock type = %q, want %q", got, TypeFbs)
	}
}
