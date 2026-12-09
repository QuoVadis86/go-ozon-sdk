package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	ozon "github.com/QuoVadis86/go-ozon-sdk"
)

type methodGuide struct {
	Summary        string
	Effect         string
	Template       json.RawMessage
	ResponsePaths  []string
	Pagination     string
	Interpretation string
	RecentDays     int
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
		RecentDays:     7,
		HistoryDays:    89,
		ResponsePaths:  []string{"postings[].order_id", "postings[].order_number", "postings[].posting_number", "postings[].in_process_at", "postings[].status", "has_next", "cursor"},
		Pagination:     "Pass response.cursor into the next request while has_next is true.",
		Interpretation: "Template: last 7 days. For history: consecutive 89-day windows; dedupe postings. One order may have multiple postings.",
	},
	"FBO.PostingFbpList": {
		Summary:        "分页查询 FBO 货件列表",
		Effect:         "read",
		RecentDays:     7,
		HistoryDays:    89,
		ResponsePaths:  []string{"postings[].order_id", "postings[].order_number", "postings[].posting_number", "postings[].order_date", "postings[].status", "cursor"},
		Pagination:     "Pass a nonempty response.cursor into the next request; stop when it is empty or no postings are returned.",
		Interpretation: "Template: last 7 days. For history: consecutive 89-day windows; dedupe postings. One order may have multiple postings.",
	},
	"Review.ReviewListV2": {
		Summary:        "分页查询商品评价",
		Effect:         "read",
		RecentDays:     7,
		ResponsePaths:  []string{"reviews[]", "has_next", "last_id"},
		Pagination:     "Pass response.last_id into the next request while has_next is true.",
		Interpretation: "The template covers the last 7 days. Ozon may require a subscription to access reviews (HTTP 403).",
	},
}

type findMatch struct {
	Service         string          `json:"service"`
	Method          string          `json:"method"`
	Summary         string          `json:"summary"`
	Deprecated      bool            `json:"deprecated"`
	Effect          string          `json:"effect"`
	Path            string          `json:"path,omitempty"`
	HTTPMethod      string          `json:"http_method,omitempty"`
	RequestRequired []string        `json:"request_required,omitempty"`
	RequiredPaths   []string        `json:"request_required_paths,omitempty"`
	RequestOneOf    [][]string      `json:"request_one_of,omitempty"`
	RequestTemplate json.RawMessage `json:"request_template,omitempty"`
	TemplateSource  string          `json:"template_source,omitempty"`
	RequestParams   []fieldHint     `json:"request_parameters,omitempty"`
	ResponseFields  []string        `json:"response_fields"`
	ResponsePaths   []string        `json:"response_paths,omitempty"`
	Pagination      string          `json:"pagination,omitempty"`
	Interpretation  string          `json:"interpretation,omitempty"`
	HistoryDays     int             `json:"history_window_days,omitempty"`
	Call            []string        `json:"call"`
}

type fieldHint struct {
	Path        string `json:"path"`
	Type        string `json:"type"`
	Required    bool   `json:"required,omitempty"`
	Description string `json:"description,omitempty"`
}

func findCommand(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("find", flag.ContinueOnError)
	limit := fs.Int("limit", 3, "maximum matching methods (1-10)")
	if helped, err := parseFlags(fs, args, out); helped || err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return errors.New("usage: ozon find [--limit N] <keywords>")
	}
	if *limit < 1 || *limit > 10 {
		return errors.New("--limit must be between 1 and 10")
	}
	query := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if query == "" {
		return errors.New("search keywords cannot be empty")
	}
	var listing bytes.Buffer
	if err := listCommand([]string{"--json"}, &listing, io.Discard); err != nil {
		return err
	}
	var methods []methodInfo
	if err := json.Unmarshal(listing.Bytes(), &methods); err != nil {
		return err
	}
	type ranked struct {
		info  methodInfo
		score int
	}
	var matches []ranked
	for _, method := range methods {
		score := methodSearchScore(query, method)
		if score > 0 {
			matches = append(matches, ranked{method, score})
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score > matches[j].score
		}
		left, right := matches[i].info, matches[j].info
		if len(left.Method) != len(right.Method) {
			return len(left.Method) < len(right.Method)
		}
		return left.Service+"."+left.Method < right.Service+"."+right.Method
	})
	if len(matches) > *limit {
		matches = matches[:*limit]
	}
	client := ozon.NewClient("", "", nil)
	result := make([]findMatch, 0, len(matches))
	for index, ranked := range matches {
		info := ranked.info
		guide := methodGuides[info.Service+"."+info.Method]
		op := operationFor(info.Service, info.Method)
		match := findMatch{
			Service: info.Service, Method: info.Method, Summary: firstSummary(info.Description),
			Deprecated: info.Deprecated, Effect: guide.Effect, Path: op.Path, HTTPMethod: op.HTTPMethod,
			RequestRequired: op.RequestRequired, RequestOneOf: op.RequestOneOf,
			Call: []string{"ozon", "call"},
		}
		if guide.Summary != "" {
			match.Summary = guide.Summary
		}
		if match.Effect == "" {
			match.Effect = "unknown"
		}
		for _, name := range op.RequestRequired {
			match.RequiredPaths = append(match.RequiredPaths, name)
		}
		for prefix, names := range op.NestedRequired {
			for _, name := range names {
				match.RequiredPaths = append(match.RequiredPaths, prefix+"."+name)
			}
		}
		sort.Strings(match.RequiredPaths)
		if info.HasRequest {
			match.Call = append(match.Call, "--input", "-")
		}
		match.Call = append(match.Call, info.Service, info.Method)
		if index == 0 {
			match.ResponsePaths = guide.ResponsePaths
			match.Pagination = guide.Pagination
			match.Interpretation = guide.Interpretation
			match.HistoryDays = guide.HistoryDays
		}
		if index == 0 && guide.RecentDays != 0 {
			now := time.Now().UTC()
			from, to := now.AddDate(0, 0, -guide.RecentDays).Format(time.RFC3339), now.Format(time.RFC3339)
			var template map[string]interface{}
			if info.Service == "Review" && info.Method == "ReviewListV2" {
				template = map[string]interface{}{"filters": map[string]interface{}{"published_from": from, "published_to": to, "status": "ALL", "order_status": "ALL"}, "limit": 20, "sort_dir": "DESC"}
			} else {
				template = map[string]interface{}{"filter": map[string]interface{}{"since": from, "to": to}, "limit": 100}
			}
			match.RequestTemplate, _ = json.Marshal(template)
			match.TemplateSource = "maintained_guide"
		} else if index == 0 && len(guide.Template) != 0 {
			match.RequestTemplate, match.TemplateSource = guide.Template, "maintained_guide"
		} else if index == 0 && guide.Effect == "read" && len(op.RequestExample) != 0 && len(op.RequestExample) <= 600 {
			match.RequestTemplate, match.TemplateSource = op.RequestExample, "swagger_example"
		}
		svc, _, err := service(client, info.Service)
		if err != nil {
			return err
		}
		method := svc.MethodByName(info.Method)
		if index == 0 && method.IsValid() && info.HasRequest {
			requestSchema := schemaDocument(method.Type().In(1))
			addRequestConstraints(requestSchema, op)
			match.RequestParams = requestFieldHints(requestSchema, op)
		}
		if method.IsValid() && method.Type().NumOut() == 2 {
			responseSchema := schemaDocument(method.Type().Out(0))
			match.ResponseFields = rootSchemaFields(responseSchema)
			if index == 0 && len(match.ResponsePaths) == 0 {
				match.ResponsePaths = responsePathPreview(responseSchema)
			}
		} else {
			match.ResponseFields = []string{"ok"}
		}
		result = append(result, match)
	}
	hint := ""
	if len(result) == 0 {
		hint = "No keyword match. Try fewer API keywords or inspect ozon list --json."
	}
	return writeJSON(out, struct {
		Query   string      `json:"query"`
		Matches []findMatch `json:"matches"`
		Hint    string      `json:"hint,omitempty"`
	}{Query: query, Matches: result, Hint: hint})
}

func requestFieldHints(schema map[string]interface{}, op operationDoc) []fieldHint {
	properties, _ := schema["properties"].(map[string]interface{})
	var names []string
	for name := range properties {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		iRequired, jRequired := containsString(op.RequestRequired, names[i]), containsString(op.RequestRequired, names[j])
		if iRequired != jRequired {
			return iRequired
		}
		return names[i] < names[j]
	})
	if len(names) > 12 {
		names = names[:12]
	}
	result := make([]fieldHint, 0, len(names)+len(op.NestedRequired)*2)
	for _, name := range names {
		result = append(result, hintForPath(schema, name, containsString(op.RequestRequired, name)))
	}
	var nested []string
	for parent, required := range op.NestedRequired {
		for _, name := range required {
			nested = append(nested, parent+"."+name)
		}
	}
	sort.Strings(nested)
	for _, path := range nested {
		if len(result) >= 20 {
			break
		}
		result = append(result, hintForPath(schema, path, true))
	}
	return result
}

func hintForPath(schema map[string]interface{}, path string, required bool) fieldHint {
	node := nestedSchema(schema, path)
	hint := fieldHint{Path: path, Type: "unknown", Required: required}
	if node == nil {
		return hint
	}
	if kind, ok := node["type"].(string); ok {
		hint.Type = kind
	}
	if description, ok := node["description"].(string); ok {
		hint.Description = firstSummary(description)
	}
	return hint
}

func containsString(values []string, value string) bool {
	for _, item := range values {
		if item == value {
			return true
		}
	}
	return false
}

func responsePathPreview(schema map[string]interface{}) []string {
	defs, _ := schema["$defs"].(map[string]map[string]interface{})
	var paths []string
	var visit func(map[string]interface{}, string, int)
	visit = func(node map[string]interface{}, path string, depth int) {
		if len(paths) >= 12 {
			return
		}
		if ref, _ := node["$ref"].(string); ref != "" {
			node = defs[strings.TrimPrefix(ref, "#/$defs/")]
			if node == nil {
				return
			}
		}
		if node["type"] == "array" {
			path += "[]"
			child, _ := node["items"].(map[string]interface{})
			if child != nil && depth < 2 {
				visit(child, path, depth+1)
				return
			}
		}
		properties, _ := node["properties"].(map[string]interface{})
		if len(properties) == 0 || depth >= 2 {
			if path != "" {
				paths = append(paths, path)
			}
			return
		}
		var names []string
		for name := range properties {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			child, _ := properties[name].(map[string]interface{})
			if child == nil {
				continue
			}
			childPath := name
			if path != "" {
				childPath = path + "." + name
			}
			visit(child, childPath, depth+1)
			if len(paths) >= 12 {
				return
			}
		}
	}
	visit(schema, "", 0)
	return paths
}

func firstSummary(description string) string {
	summary := strings.TrimSpace(strings.Split(description, "\n")[0])
	if utf8.RuneCountInString(summary) > 120 {
		return string([]rune(summary)[:120]) + "…"
	}
	return summary
}

func rootSchemaFields(schema map[string]interface{}) []string {
	properties, _ := schema["properties"].(map[string]interface{})
	fields := make([]string, 0, len(properties))
	for name := range properties {
		fields = append(fields, name)
	}
	sort.Strings(fields)
	if len(fields) > 20 {
		fields = fields[:20]
	}
	return fields
}

// methodSearchScore matches every supplied API keyword against bundled method
// names, paths, and descriptions. The caller decides which keywords to use.
func methodSearchScore(query string, info methodInfo) int {
	method := strings.ToLower(info.Method)
	service := strings.ToLower(info.Service)
	normalized := strings.ToLower(strings.TrimSpace(query))
	if normalized == method || normalized == service+"."+method {
		return 100
	}
	path := strings.ToLower(operationFor(info.Service, info.Method).Path)
	description := strings.ToLower(firstSummary(info.Description))
	score := 0
	for _, word := range strings.Fields(strings.ToLower(query)) {
		word = strings.Trim(word, ",.;:/")
		if word == "" {
			continue
		}
		variants := []string{word}
		if strings.HasSuffix(word, "s") && len(word) > 4 {
			variants = append(variants, strings.TrimSuffix(word, "s"))
		}
		matched := 0
		for _, term := range variants {
			switch {
			case strings.Contains(method, term):
				matched = 12
			case strings.Contains(path, term):
				if matched < 8 {
					matched = 8
				}
			case service == term:
				if matched < 4 {
					matched = 4
				}
			case strings.Contains(description, term):
				if matched < 2 {
					matched = 2
				}
			}
		}
		if matched == 0 {
			return 0
		}
		score += matched
	}
	if score == 0 {
		return 0
	}
	if !strings.Contains(normalized, "update") && !strings.Contains(normalized, "import") && !strings.Contains(normalized, "create") && !strings.Contains(normalized, "delete") {
		if strings.HasPrefix(method, "get") || strings.HasSuffix(method, "list") || strings.Contains(method, "listv") {
			score += 2
		}
	}
	if info.Deprecated {
		score -= 8
	}
	if score < 1 {
		return 1
	}
	return score
}
