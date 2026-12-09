package main

import (
	"encoding/json"
	"time"
)

type methodGuide struct {
	Summary        string
	Effect         string
	Template       json.RawMessage
	TemplateFor    func(time.Time) json.RawMessage
	ResponsePaths  []string
	Pagination     string
	Interpretation string
	HistoryDays    int
}

// These are verified task hints, not inferred from the HTTP verb: Ozon reads often use POST.
var methodGuides = map[string]methodGuide{
	"Prices.GetProductInfoStocks": {
		Summary:        "查询商品库存；ALL 包含未归档商品，已归档商品需另查 ARCHIVED",
		Effect:         "read",
		Template:       json.RawMessage(`{"filter":{"visibility":"ALL"},"limit":1000}`),
		ResponsePaths:  []string{"total", "items[].offer_id", "items[].stocks[].type", "items[].stocks[].present", "items[].stocks[].reserved", "cursor"},
		Pagination:     "Pass response.cursor into the next request; stop when items is empty or the reported total is reached. Use visibility ARCHIVED separately for archived products.",
		Interpretation: "ALL excludes archived products. Query ARCHIVED separately for every product; use the warehouse stock method for per-warehouse FBS quantities.",
	},
	"Prices.GetProductInfoStocksByWarehouseFbsV2": {
		Summary:       "按货号或 SKU 查询 FBS 仓库库存",
		Effect:        "read",
		Template:      json.RawMessage(`{"limit":1000,"offer_id":["<offer-id>"]}`),
		ResponsePaths: []string{"products[].offer_id", "products[].warehouse_name", "products[].free_stock", "products[].present", "has_next", "cursor"},
		Pagination:    "Use response.cursor while has_next is true.",
	},
	"Prices.GetProductInfoPrices": {
		Summary:       "分页查询商品价格",
		Effect:        "read",
		Template:      json.RawMessage(`{"filter":{},"limit":100}`),
		ResponsePaths: []string{"items[]", "total", "cursor"},
		Pagination:    "Pass response.cursor into the next request until the reported total is reached or items is empty.",
	},
	"Prices.ProductsStocksV2": {
		Summary:       "修改卖家仓库的商品库存数量",
		Effect:        "write",
		ResponsePaths: []string{"result[].updated", "result[].errors"},
	},
	"Product.GetUploadQuota": {
		Summary:        "查询商品创建、更新与解档额度",
		Effect:         "read",
		ResponsePaths:  []string{"daily_create.limit", "daily_create.usage", "total.limit", "total.usage", "total.quota_by_category[]"},
		Interpretation: "Daily creation remaining is max(daily_create.limit - daily_create.usage, 0), also subject to total and category limits.",
	},
	"Product.GetProductList": {
		Summary:       "分页列出商品及状态",
		Effect:        "read",
		Template:      json.RawMessage(`{"filter":{"visibility":"ALL"},"limit":100}`),
		ResponsePaths: []string{"result.items[]", "result.last_id", "result.total"},
		Pagination:    "Pass result.last_id into the next request until it is empty.",
	},
	"FBS.PostingFbsList": {
		Summary:        "分页查询 FBS 货件列表",
		Effect:         "read",
		TemplateFor:    recentPostingTemplate,
		HistoryDays:    89,
		ResponsePaths:  []string{"postings[].order_id", "postings[].order_number", "postings[].posting_number", "postings[].in_process_at", "postings[].status", "has_next", "cursor"},
		Pagination:     "Pass response.cursor into the next request while has_next is true.",
		Interpretation: "Template: last 7 days. For history: consecutive 89-day windows; dedupe postings. One order may have multiple postings.",
	},
	"FBO.PostingFbpList": {
		Summary:        "分页查询 FBO 货件列表",
		Effect:         "read",
		TemplateFor:    recentPostingTemplate,
		HistoryDays:    89,
		ResponsePaths:  []string{"postings[].order_id", "postings[].order_number", "postings[].posting_number", "postings[].order_date", "postings[].status", "cursor"},
		Pagination:     "Pass a nonempty response.cursor into the next request; stop when it is empty or no postings are returned.",
		Interpretation: "Template: last 7 days. For history: consecutive 89-day windows; dedupe postings. One order may have multiple postings.",
	},
	"Review.ReviewListV2": {
		Summary:        "分页查询商品评价",
		Effect:         "read",
		TemplateFor:    recentReviewTemplate,
		ResponsePaths:  []string{"reviews[]", "has_next", "last_id"},
		Pagination:     "Pass response.last_id into the next request while has_next is true.",
		Interpretation: "The template covers the last 7 days. Ozon may require a subscription to access reviews (HTTP 403).",
	},
}

func (guide methodGuide) requestTemplate(example json.RawMessage, now time.Time) (json.RawMessage, string) {
	if guide.TemplateFor != nil {
		return guide.TemplateFor(now), "maintained_guide"
	}
	if len(guide.Template) != 0 {
		return guide.Template, "maintained_guide"
	}
	if guide.Effect == "read" && len(example) != 0 && len(example) <= 600 {
		return example, "swagger_example"
	}
	return nil, ""
}

func recentPostingTemplate(now time.Time) json.RawMessage {
	data, _ := json.Marshal(map[string]interface{}{
		"filter": map[string]interface{}{
			"since": now.AddDate(0, 0, -7).Format(time.RFC3339),
			"to":    now.Format(time.RFC3339),
		},
		"limit": 100,
	})
	return data
}

func recentReviewTemplate(now time.Time) json.RawMessage {
	data, _ := json.Marshal(map[string]interface{}{
		"filters": map[string]interface{}{
			"published_from": now.AddDate(0, 0, -7).Format(time.RFC3339),
			"published_to":   now.Format(time.RFC3339),
			"status":         "ALL",
			"order_status":   "ALL",
		},
		"limit":    20,
		"sort_dir": "DESC",
	})
	return data
}
