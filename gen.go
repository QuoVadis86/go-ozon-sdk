//go:build ignore

package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

func sortedKeys[V any](items map[string]V) []string {
	keys := make([]string, 0, len(items))
	for key := range items {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// orderedKeys retains the order already published in generated Go code and
// appends keys introduced by a newer Swagger in lexical order.
func orderedKeys[V any](items map[string]V, existing []string) []string {
	keys := make([]string, 0, len(items))
	seen := make(map[string]bool, len(items))
	for _, key := range existing {
		if _, ok := items[key]; ok && !seen[key] {
			keys = append(keys, key)
			seen[key] = true
		}
	}
	for _, key := range sortedKeys(items) {
		if !seen[key] {
			keys = append(keys, key)
		}
	}
	return keys
}

type generatedLayout struct {
	types   []string
	fields  map[string][]string
	methods []string
}

func readGeneratedLayout(dir string) generatedLayout {
	layout := generatedLayout{fields: map[string][]string{}}
	for _, fileName := range []string{"types.go", "service.go"} {
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, fileName), nil, 0)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			panic(err)
		}
		for _, decl := range file.Decls {
			switch node := decl.(type) {
			case *ast.GenDecl:
				if fileName != "types.go" || node.Tok != token.TYPE {
					continue
				}
				for _, spec := range node.Specs {
					typ := spec.(*ast.TypeSpec)
					layout.types = append(layout.types, typ.Name.Name)
					body, ok := typ.Type.(*ast.StructType)
					if !ok {
						continue
					}
					for _, field := range body.Fields.List {
						if field.Tag == nil {
							continue
						}
						tag, err := strconv.Unquote(field.Tag.Value)
						if err != nil {
							panic(err)
						}
						name := strings.Split(reflect.StructTag(tag).Get("json"), ",")[0]
						if name == "type_" {
							name = "type"
						}
						if name != "" && name != "-" {
							layout.fields[typ.Name.Name] = append(layout.fields[typ.Name.Name], name)
						}
					}
				}
			case *ast.FuncDecl:
				if fileName == "service.go" && node.Recv != nil {
					layout.methods = append(layout.methods, node.Name.Name)
				}
			}
		}
	}
	return layout
}

func orderByExisting[T any](items []T, name func(T) string, existing []string) {
	rank := make(map[string]int, len(existing))
	for i, key := range existing {
		rank[key] = i
	}
	sort.SliceStable(items, func(i, j int) bool {
		a, aFound := rank[name(items[i])]
		b, bFound := rank[name(items[j])]
		if aFound && bFound {
			return a < b
		}
		if aFound != bFound {
			return aFound
		}
		return name(items[i]) < name(items[j])
	})
}

var (
	camelRe = regexp.MustCompile(`[._\-/]`)
	abrMap  = map[string]string{
		"id": "ID", "sku": "SKU", "url": "URL", "json": "JSON",
		"html": "HTML", "api": "API", "fbs": "FBS", "fbo": "FBO",
		"rfbs": "RFBS", "pdf": "PDF", "png": "PNG", "ettn": "ETTN",
		"gtd": "GTD", "ttn": "TTN", "tpl": "TPL", "dlv": "DLV",
		"erfbs": "ERFBS", "fbp": "FBP",
	}
	tagDir = map[string]string{
		"SellerInfo": "seller", "APIkey": "seller",
		"CategoryAPI": "category", "ProductAPI": "product",
		"Prices&StocksAPI": "prices", "BarcodeAPI": "barcode",
		"WarehouseAPI": "warehouse", "FBSWarehouseSetup": "warehouse",
		"FBS": "fbs", "FBS&rFBSMarks": "fbs", "DeliveryFBS": "fbs", "DeliveryrFBS": "fbs",
		"FBO": "fbo", "DeliveryFBP": "fbo", "DeliveryFBPDraft": "fbo",
		"DraftDirectFBP": "fbo", "DraftDropOffFBP": "fbo", "DraftPickupFBP": "fbo",
		"OrderDirectFBP": "fbo", "OrderDropOffFBP": "fbo", "OrderPickupFBP": "fbo",
		"FinanceAPI": "finance", "ReportAPI": "report",
		"Promos": "promo", "PromosBeta": "promo", "SellerActions": "promo",
		"PricingStrategyAPI": "pricing",
		"ReviewAPI":          "review", "ReviewAPIBeta": "review", "Questions&Answers": "review",
		"ChatAPI": "chat", "Notification": "notification",
		"ReturnsAPI": "returns", "RFBSReturnsAPI": "returns",
		"ReturnAPI": "returns", "CancellationAPI": "returns",
		"Pass": "pass", "SellerRating": "rating", "PolygonAPI": "delivery",
		"BetaMethod": "beta", "Examples": "beta",
		"Premium": "premium", "BrandAPI": "certificate", "CertificationAPI": "certificate",
	}
)

func toCamel(s string) string {
	parts := camelRe.Split(s, -1)
	var r string
	for _, p := range parts {
		if p == "" {
			continue
		}
		l := strings.ToLower(p)
		if v, ok := abrMap[l]; ok {
			r += v
		} else {
			r += strings.ToUpper(p[:1]) + p[1:]
		}
	}
	if r == "" {
		return "X"
	}
	return r
}

func toGoName(s string) string {
	s = strings.ReplaceAll(s, "-", "_")
	parts := strings.Split(s, "_")
	var r string
	for _, p := range parts {
		if p == "" {
			continue
		}
		l := strings.ToLower(p)
		if v, ok := abrMap[l]; ok {
			r += v
		} else {
			r += strings.ToUpper(p[:1]) + p[1:]
		}
	}
	if r != "" && r[0] >= '0' && r[0] <= '9' {
		r = "X" + r
	}
	return r
}

type Schema struct {
	Type        string                 `json:"type"`
	Properties  map[string]interface{} `json:"properties"`
	Items       *Schema                `json:"items"`
	Enum        []interface{}          `json:"enum"`
	Description string                 `json:"description"`
	Title       string                 `json:"title"`
	Ref         string                 `json:"$ref"`
	Format      string                 `json:"format"`
	Nullable    bool                   `json:"nullable"`
}

// resolveFieldType determines the Go type for a property, handling enums, arrays, etc.
func resolveFieldType(p map[string]interface{}, cache map[string]string, schemas map[string]Schema) string {
	ref, _ := p["$ref"].(string)
	typ, _ := p["type"].(string)
	fmt := ""
	if f, ok := p["format"].(string); ok {
		fmt = f
	}

	// Some Ozon arrays put the item $ref beside a null items field.
	// Resolve array shape before a property-level $ref.
	if itemsValue := p["items"]; itemsValue != nil {
		itemsRaw, _ := json.Marshal(p["items"])
		var items Schema
		json.Unmarshal(itemsRaw, &items)
		itemType := resolveFieldTypeFromSchema(&items, cache, schemas)
		return "[]" + itemType
	}
	if typ == "array" {
		if ref != "" {
			return "[]" + resolveFieldTypeFromSchema(&Schema{Ref: ref}, cache, schemas)
		}
		return "[]any"
	}
	if ref != "" {
		return resolveFieldTypeFromSchema(&Schema{Ref: ref}, cache, schemas)
	}

	switch typ {
	case "string":
		return "string"
	case "enum":
		return "string"
	case "timestamp":
		return "string"
	case "integer":
		if fmt == "int32" {
			return "int32"
		}
		return "int64"
	case "number":
		return "float64"
	case "boolean":
		return "bool"
	case "object":
		return "map[string]any"
	default:
		return "any"
	}
}

func resolveFieldTypeFromSchema(s *Schema, cache map[string]string, schemas map[string]Schema) string {
	if s == nil {
		return "any"
	}
	if s.Items != nil {
		return "[]" + resolveFieldTypeFromSchema(s.Items, cache, schemas)
	}
	if s.Type == "array" {
		if s.Ref != "" {
			return "[]" + resolveFieldTypeFromSchema(&Schema{Ref: s.Ref}, cache, schemas)
		}
		return "[]any"
	}
	if s.Ref != "" {
		rname := strings.TrimPrefix(s.Ref, "#/components/schemas/")
		if t, ok := cache[rname]; ok {
			return t
		}
		return "any"
	}
	switch s.Type {
	case "string":
		return "string"
	case "enum":
		return "string"
	case "timestamp":
		return "string"
	case "integer":
		if s.Format == "int32" {
			return "int32"
		}
		return "int64"
	case "number":
		return "float64"
	case "boolean":
		return "bool"
	case "object":
		return "map[string]any"
	default:
		return "any"
	}
}

func containsAny(s string, list []string) bool {
	for _, item := range list {
		if s == item {
			return true
		}
	}
	return false
}

func truncateRunes(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}

var cyrillicToLatin = func() map[rune]string {
	m := map[rune]string{}
	// Lowercase
	for r, l := range map[rune]string{
		'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d",
		'е': "e", 'ё': "yo", 'ж': "zh", 'з': "z", 'и': "i",
		'й': "y", 'к': "k", 'л': "l", 'м': "m", 'н': "n",
		'о': "o", 'п': "p", 'р': "r", 'с': "c", 'т': "t",
		'у': "u", 'ф': "f", 'х': "h", 'ц': "ts", 'ч': "ch",
		'ш': "sh", 'щ': "sch", 'ъ': "'", 'ы': "y", 'ь': "'",
		'э': "e", 'ю': "yu", 'я': "ya",
	} {
		m[r] = l
	}
	// Uppercase
	for r, l := range map[rune]string{
		'А': "A", 'Б': "B", 'В': "V", 'Г': "G", 'Д': "D",
		'Е': "E", 'Ё': "Yo", 'Ж': "Zh", 'З': "Z", 'И': "I",
		'Й': "Y", 'К': "K", 'Л': "L", 'М': "M", 'Н': "N",
		'О': "O", 'П': "P", 'Р': "R", 'С': "S", 'Т': "T",
		'У': "U", 'Ф': "F", 'Х': "H", 'Ц': "Ts", 'Ч': "Ch",
		'Ш': "Sh", 'Щ': "Sch", 'Ъ': "'", 'Ы': "Y", 'Ь': "'",
		'Э': "E", 'Ю': "Yu", 'Я': "Ya",
	} {
		m[r] = l
	}
	return m
}()

func transliterateCyrillic(s string) string {
	var b strings.Builder
	for _, r := range s {
		if lat, ok := cyrillicToLatin[r]; ok {
			b.WriteString(lat)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func sanitizeComment(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\t", " ")
	var clean []byte
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size <= 1 {
			i++
			continue
		}
		clean = append(clean, []byte(string(r))...)
		i += size
	}
	s = string(clean)
	s = transliterateCyrillic(s)
	for strings.Contains(s, "  ") {
		s = strings.ReplaceAll(s, "  ", " ")
	}
	return strings.TrimSpace(truncateRunes(s, 120))
}

var enumRe = regexp.MustCompile("`([^`]+)`")

// extractEnumValues parses field description for inline enum values like:
// - `value` — description
// Returns deduplicated non-boolean string values.
func extractEnumValues(desc string) []string {
	vals, _ := extractEnumValuesWithDesc(desc)
	return vals
}

// extractEnumValuesWithDesc returns values and their descriptions.
// Parses lines like: "- `value` — description" or "- `value`--description"
// Only matches values on lines that START with a dash/asterisk/bullet, not inline backtick mentions.
func extractEnumValuesWithDesc(desc string) ([]string, []string) {
	if desc == "" {
		return nil, nil
	}
	boolSet := map[string]bool{"true": true, "false": true, "0": true, "1": true, "yes": true, "no": true}
	seen := map[string]bool{}
	var vals []string
	var valDescs []string

	for _, line := range strings.Split(desc, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// Must start with a list marker (dash, asterisk, bullet)
		if !strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "*") && !strings.HasPrefix(line, "–") && !strings.HasPrefix(line, "—") {
			continue
		}
		// Remove the leading list marker and whitespace
		rest := strings.TrimLeft(line, "-–—* \t")
		// Find backtick-delimited value at the start of the rest
		if !strings.HasPrefix(rest, "`") {
			continue
		}
		rest = rest[1:] // skip opening backtick
		endIdx := strings.Index(rest, "`")
		if endIdx < 0 {
			continue
		}
		v := rest[:endIdx]
		rest = rest[endIdx+1:] // skip closing backtick

		v = strings.TrimSpace(v)
		if v == "" || boolSet[strings.ToLower(v)] {
			continue
		}
		if seen[v] {
			continue
		}
		seen[v] = true
		vals = append(vals, v)

		// Extract description after the value (after separator like — or -)
		rest = strings.TrimSpace(rest)
		d := ""
		if len(rest) > 0 {
			// Skip separator characters (—, –, -)
			sepLen := 0
			for _, r := range rest {
				if r == '—' || r == '–' || r == '-' || r == ' ' {
					sepLen += len(string(r))
				} else {
					break
				}
			}
			d = strings.TrimSpace(rest[sepLen:])
			// Remove trailing punctuation
			d = strings.TrimRight(d, "。.;;,， ")
		}
		valDescs = append(valDescs, d)
	}

	if len(vals) < 2 {
		return nil, nil
	}
	return vals, valDescs
}

// shortName shortens a struct+field name to a minimal but meaningful type name.
// It uses just the field name, with struct context only when needed for uniqueness.
func shortName(structName, fieldName string) string {
	fn := toGoName(fieldName)
	// If field name is already distinctive enough, use it alone
	if len(fn) >= 3 {
		return fn
	}
	// Otherwise combine with the last meaningful part of struct name
	parts := splitCamel(structName)
	if len(parts) > 1 {
		return parts[len(parts)-1] + fn
	}
	return fn
}

func splitCamel(s string) []string {
	var parts []string
	var cur []rune
	for _, r := range s {
		if r >= 'A' && r <= 'Z' && len(cur) > 0 {
			parts = append(parts, string(cur))
			cur = []rune{r}
		} else {
			cur = append(cur, r)
		}
	}
	if len(cur) > 0 {
		parts = append(parts, string(cur))
	}
	return parts
}

// shortEnumTypeName creates a short Go type name for an enum.
func shortEnumTypeName(structName, fieldName string, usedNames map[string]string) string {
	base := shortName(structName, fieldName)
	if _, exists := usedNames[base]; !exists {
		return base
	}
	// Collision: prepend distinguishing part from struct name
	sParts := splitCamel(toGoName(structName))
	for i := len(sParts) - 1; i >= 0; i-- {
		candidate := sParts[i] + base
		if _, exists := usedNames[candidate]; !exists {
			return candidate
		}
	}
	return toGoName(structName + "_" + fieldName)
}

// cleanEnumValue sanitizes a raw enum value string into a Go identifier fragment.
func cleanEnumValue(value string) string {
	s := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			return r
		}
		return '_'
	}, value)
	s = strings.Trim(s, "_")
	if s == "" || (s[0] >= '0' && s[0] <= '9') {
		s = "V" + s
	}
	return s
}

// valueToCamel converts a raw value like "FBS_DELIVERY" to "FBSDelivery" or "pending" to "Pending".
func valueToCamel(value string) string {
	clean := cleanEnumValue(value)
	parts := strings.Split(clean, "_")
	var cased []string
	for _, p := range parts {
		if p == "" {
			continue
		}
		allUpper := strings.ToUpper(p) == p
		if len(p) <= 3 && allUpper {
			// Short all-caps like FBS, ID -> keep uppercase
			cased = append(cased, p)
		} else if allUpper {
			// Long all-caps like DELIVERY -> capitalize first letter
			cased = append(cased, strings.ToUpper(p[:1])+strings.ToLower(p[1:]))
		} else {
			cased = append(cased, strings.ToUpper(p[:1])+p[1:])
		}
	}
	return strings.Join(cased, "")
}

var (
	enumTypeGenerated map[string]bool
	allGeneratedTypes map[string]bool
	enumNameUsed      map[string]string
	needsEnumImport   bool
)

// sharedEnumTypes maps per-package inline enum type names to the shared enum package type.
// When a generated field references one of these types, gen.go uses the shared type directly
// instead of generating a local type+const block.
var sharedEnumTypes = map[string]string{
	"CurrencyCode":  "enum.CurrencyCode",
	"Currency":      "enum.CurrencyCode", // seller package uses "Currency"
	"Vat":           "enum.Vat",
	"WeightUnit":    "enum.WeightUnit",
	"DimensionUnit": "enum.DimensionUnit",
}

func appendType(out *[]string, name string, s Schema, cache map[string]string, schemas map[string]Schema, fieldOrder []string) {
	if len(s.Properties) == 0 && s.Type == "string" {
		if _, shared := sharedEnumTypes[name]; shared {
			allGeneratedTypes[name] = true
			return
		}
	}
	if s.Description != "" {
		*out = append(*out, fmt.Sprintf("// %s", sanitizeComment(s.Description)))
	}
	if len(s.Properties) == 0 {
		if allGeneratedTypes[name] {
			*out = append(*out, "")
			return
		}
		allGeneratedTypes[name] = true
		switch s.Type {
		case "array":
			itemType := "any"
			if s.Items != nil {
				itemType = resolveFieldTypeFromSchema(s.Items, cache, schemas)
			}
			*out = append(*out, fmt.Sprintf("type %s []%s", name, itemType))
		case "string":
			*out = append(*out, fmt.Sprintf("type %s string", name))
			if len(s.Enum) > 0 {
				*out = append(*out, "const (")
				usedNames := map[string]bool{}
				for _, ev := range s.Enum {
					val := fmt.Sprintf("%v", ev)
					constName := name + valueToCamel(val)
					if usedNames[constName] {
						suffix := 1
						for usedNames[fmt.Sprintf("%s_%d", constName, suffix)] {
							suffix++
						}
						constName = fmt.Sprintf("%s_%d", constName, suffix)
					}
					usedNames[constName] = true
					*out = append(*out, fmt.Sprintf("\t%s %s = %q", constName, name, val))
				}
				*out = append(*out, ")")
			} else if vals, valDescs := extractEnumValuesWithDesc(s.Description); len(vals) >= 2 {
				*out = append(*out, "const (")
				usedNames := map[string]bool{}
				for i, v := range vals {
					constName := name + valueToCamel(v)
					if usedNames[constName] {
						suffix := 1
						for usedNames[fmt.Sprintf("%s_%d", constName, suffix)] {
							suffix++
						}
						constName = fmt.Sprintf("%s_%d", constName, suffix)
					}
					usedNames[constName] = true
					line := fmt.Sprintf("\t%s %s = %q", constName, name, v)
					if i < len(valDescs) && valDescs[i] != "" {
						line += fmt.Sprintf(" // %s", sanitizeComment(valDescs[i]))
					}
					*out = append(*out, line)
				}
				*out = append(*out, ")")
			}
		case "integer":
			*out = append(*out, fmt.Sprintf("type %s int64", name))
		case "number":
			*out = append(*out, fmt.Sprintf("type %s float64", name))
		case "boolean":
			*out = append(*out, fmt.Sprintf("type %s bool", name))
		default:
			*out = append(*out, fmt.Sprintf("type %s any", name))
		}
		*out = append(*out, "")
		return
	}

	// First pass: collect inline enum definitions and generate type+const blocks
	type enumDef struct {
		typeName   string
		values     []string
		valueDescs []string
	}
	var enums []enumDef
	for _, pn := range orderedKeys(s.Properties, fieldOrder) {
		pv := s.Properties[pn]
		pvMap, _ := pv.(map[string]interface{})
		if pvMap == nil {
			continue
		}
		desc, _ := pvMap["description"].(string)
		vals, valDescs := extractEnumValuesWithDesc(desc)
		if vals == nil {
			continue
		}
		typeName := shortEnumTypeName(name, pn, enumNameUsed)
		if _, ok := sharedEnumTypes[typeName]; ok {
			needsEnumImport = true
			continue
		}
		enums = append(enums, enumDef{
			typeName:   typeName,
			values:     vals,
			valueDescs: valDescs,
		})
	}

	// Generate enum types and constants before the struct
	for _, e := range enums {
		if allGeneratedTypes[e.typeName] {
			continue
		}
		allGeneratedTypes[e.typeName] = true
		*out = append(*out, fmt.Sprintf("// %s values", e.typeName))
		*out = append(*out, fmt.Sprintf("type %s string", e.typeName))
		*out = append(*out, "const (")
		usedNames := map[string]bool{}
		for i, v := range e.values {
			constName := e.typeName + valueToCamel(v)
			if usedNames[constName] {
				suffix := 1
				for usedNames[fmt.Sprintf("%s_%d", constName, suffix)] {
					suffix++
				}
				constName = fmt.Sprintf("%s_%d", constName, suffix)
			}
			usedNames[constName] = true
			line := fmt.Sprintf("\t%s %s = %q", constName, e.typeName, v)
			if i < len(e.valueDescs) && e.valueDescs[i] != "" {
				line += fmt.Sprintf(" // %s", sanitizeComment(e.valueDescs[i]))
			}
			*out = append(*out, line)
		}
		*out = append(*out, ")")
		*out = append(*out, "")
	}

	if allGeneratedTypes[name] {
		*out = append(*out, "")
		return
	}
	allGeneratedTypes[name] = true
	*out = append(*out, fmt.Sprintf("type %s struct {", name))
	for _, pn := range orderedKeys(s.Properties, fieldOrder) {
		pv := s.Properties[pn]
		pvMap, _ := pv.(map[string]interface{})
		if pvMap == nil {
			continue
		}
		desc, _ := pvMap["description"].(string)
		fn := toGoName(pn)
		ft := resolveFieldType(pvMap, cache, schemas)
		// Preserve the old public status fields while reflecting the newer
		// textual FBP status response in a separate field when needed.
		if name == "PostingV1GetFbpPostingResponsePosting" && pn == "status" {
			*out = append(*out, "\tStatus int64 `json:\"-\"` // Legacy numeric status from the previous Swagger.")
			*out = append(*out, "\tStatusText string `json:\"status\"` // Textual status returned by Ozon.")
			continue
		}
		preserveStringStatus := (name == "PostingV1GetFbpPostingResponsePosting" && pn == "substatus") || (name == "PostingV1PostingFbpListResponsePostings" && pn == "status")
		if preserveStringStatus {
			ft = "string"
		}
		// Ozon also returns these documented objects as arrays. Keep the old
		// public fields while adding array fields for the actual JSON shape.
		if name == "GetUploadQuotaResponseTotal" && pn == "quota_by_category" {
			*out = append(*out, "\tQuotaByCategory V4GetUploadQuotaResponseTotalQuotaByCategory `json:\"-\"` // First category, kept for SDK compatibility.")
			*out = append(*out, "\tQuotaByCategories UploadQuotaByCategoryList `json:\"quota_by_category\"` // All category quotas returned by Ozon.")
			continue
		}
		if name == "V4GetUploadQuotaResponse" && pn == "operation_limits" {
			*out = append(*out, "\tOperationLimits V4GetUploadQuotaResponseOperationLimits `json:\"-\"` // First operation limit, kept for SDK compatibility.")
			*out = append(*out, "\tOperationLimitsList UploadQuotaOperationLimitsList `json:\"operation_limits\"` // All operation limits returned by Ozon.")
			continue
		}
		// Ozon returns fractional marketing action discounts despite the int32 Swagger schema.
		if name == "MarketingAction" && pn == "value" {
			ft = "float64"
		}
		if ft == "string" && extractEnumValues(desc) != nil && !preserveStringStatus {
			typeName := shortEnumTypeName(name, pn, enumNameUsed)
			if shared, ok := sharedEnumTypes[typeName]; ok {
				ft = shared
				needsEnumImport = true
			} else {
				ft = typeName
			}
		} else if shared, ok := sharedEnumTypes[ft]; ok {
			ft = shared
			needsEnumImport = true
		}
		jtag := pn
		if pn == "type" {
			jtag = "type_"
		}
		line := fmt.Sprintf("\t%s %s `json:\"%s\"`", fn, ft, jtag)
		if desc != "" {
			comment := sanitizeComment(desc)
			if comment != "" {
				line += fmt.Sprintf(" // %s", comment)
			}
		}
		*out = append(*out, line)
	}
	// The documented object schema is also returned as a URL string by Ozon.
	if name == "GetProductAttributesResponseImage" {
		if _, hasURL := s.Properties["url"]; !hasURL {
			*out = append(*out, "\tURL string `json:\"url,omitempty\"` // URL string returned in images.")
		}
	}
	*out = append(*out, "}", "")
}

func main() {
	data, err := os.ReadFile("origin/swagger.json")
	if err != nil {
		panic(err)
	}
	var raw map[string]json.RawMessage
	json.Unmarshal(data, &raw)
	var paths map[string]map[string]json.RawMessage
	json.Unmarshal(raw["paths"], &paths)
	var comps struct {
		Schemas map[string]json.RawMessage `json:"schemas"`
	}
	json.Unmarshal(raw["components"], &comps)

	schemas := map[string]Schema{}
	for n, raw := range comps.Schemas {
		var s Schema
		json.Unmarshal(raw, &s)
		schemas[n] = s
	}
	cache := map[string]string{}
	nameCollisions := map[string]string{}
	// Keep names already exposed by the SDK when a schema name and its trimmed
	// form collide. The order of Swagger keys must not decide public Go names.
	stableSchemaNames := map[string]string{
		"FirstMileTypeEnum": "FirstMileTypeEnum",
		"RatingStatusEnum":  "StatusEnum",
		"StatusEnum":        "Status",
	}
	svcPrefixes := []string{"product", "finance", "warehouse", "seller", "fbs", "fbo", "promo", "beta", "premium", "pass", "returns", "review", "chat", "barcode", "rating", "delivery", "report", "category", "certificate"}
	for _, n := range sortedKeys(comps.Schemas) {
		if stable, ok := stableSchemaNames[n]; ok {
			cache[n] = stable
			nameCollisions[stable] = n
			continue
		}
		stripped := n
		lower := strings.ToLower(n)
		for _, p := range svcPrefixes {
			ln := len(p)
			if len(stripped) <= ln {
				continue
			}
			if lower[:ln] == p && (lower[ln:ln+1] == "." || (lower[ln] >= 'a' && lower[ln] <= 'z')) {
				// Strip if followed by dot or another lowercase letter (camelCase continuation)
				// For camelCase: productV3Xxx -> V3Xxx (strip product, keep V3)
				stripped = n[ln:]
				if lower[ln:ln+1] == "." {
					stripped = n[ln+1:]
				}
				break
			}
		}
		baseName := toCamel(stripped)
		// Strip redundant suffixes from the end only
		shortName := baseName
		for strings.HasSuffix(shortName, "Enum") || strings.HasSuffix(shortName, "List") {
			if strings.HasSuffix(shortName, "Enum") {
				shortName = shortName[:len(shortName)-4]
			} else {
				shortName = shortName[:len(shortName)-4]
			}
		}
		if shortName == "" {
			shortName = baseName
		}
		// Track name collisions: if two schemas map to the same short name, keep base for both
		if prev, exists := nameCollisions[shortName]; exists && prev != n {
			cache[n] = baseName
		} else {
			cache[n] = shortName
			nameCollisions[shortName] = n
		}
	}

	// Name collision tracking continues in per-directory generation below

	depOf := map[string]map[string]bool{}
	for sname, s := range schemas {
		depOf[sname] = map[string]bool{}
		if len(s.Properties) == 0 {
			continue
		}
		for _, pv := range s.Properties {
			pr, _ := json.Marshal(pv)
			var p struct {
				Ref   string `json:"$ref"`
				Items *struct {
					Ref string `json:"$ref"`
				} `json:"items"`
			}
			json.Unmarshal(pr, &p)
			if p.Ref != "" {
				rn := strings.TrimPrefix(p.Ref, "#/components/schemas/")
				if rn != sname {
					depOf[sname][rn] = true
				}
			}
			if p.Items != nil && p.Items.Ref != "" {
				rn := strings.TrimPrefix(p.Items.Ref, "#/components/schemas/")
				if rn != sname {
					depOf[sname][rn] = true
				}
			}
		}
	}

	type Method struct {
		Dir, Name, HTTPM, Path, ReqT, RespT, Summary string
		Deprecated                                   bool
		ReplaceWith                                  string
		Notes                                        []string
	}
	dirMethods := map[string][]Method{}
	dirDirectTypes := map[string]map[string]bool{}
	methodNames := map[string]bool{}

	for _, path := range sortedKeys(paths) {
		items := paths[path]
		for _, httpM := range sortedKeys(items) {
			raw := items[httpM]
			var item struct {
				Summary     string                     `json:"summary"`
				Description string                     `json:"description"`
				OperationID string                     `json:"operationId"`
				Tags        []string                   `json:"tags"`
				Deprecated  bool                       `json:"deprecated"`
				RequestBody *json.RawMessage           `json:"requestBody"`
				Responses   map[string]json.RawMessage `json:"responses"`
			}
			json.Unmarshal(raw, &item)
			dir := ""
			for _, t := range item.Tags {
				if d, ok := tagDir[t]; ok {
					dir = d
					break
				}
			}
			if dir == "" {
				continue
			}
			// The retired v3 attributes API is maintained in product/attributes_v3_compat.go.
			if dir == "product" && item.OperationID == "ProductAPI_GetProductAttributesV3" {
				continue
			}
			if dirDirectTypes[dir] == nil {
				dirDirectTypes[dir] = map[string]bool{}
			}

			reqT := ""
			if item.RequestBody != nil {
				var rb struct {
					Content map[string]struct {
						Schema struct {
							Ref string `json:"$ref"`
						} `json:"schema"`
					} `json:"content"`
				}
				json.Unmarshal(*item.RequestBody, &rb)
				for _, contentType := range sortedKeys(rb.Content) {
					c := rb.Content[contentType]
					if c.Schema.Ref != "" {
						sname := strings.TrimPrefix(c.Schema.Ref, "#/components/schemas/")
						reqT = cache[sname]
						dirDirectTypes[dir][sname] = true
						break
					}
				}
			}
			respT := ""
			if r, ok := item.Responses["200"]; ok {
				var rb struct {
					Content map[string]struct {
						Schema struct {
							Ref string `json:"$ref"`
						} `json:"schema"`
					} `json:"content"`
				}
				json.Unmarshal(r, &rb)
				for _, contentType := range sortedKeys(rb.Content) {
					c := rb.Content[contentType]
					if c.Schema.Ref != "" {
						sname := strings.TrimPrefix(c.Schema.Ref, "#/components/schemas/")
						respT = cache[sname]
						dirDirectTypes[dir][sname] = true
						break
					}
				}
			}

			name := item.OperationID
			parts := strings.Split(name, "_")
			if len(parts) > 1 {
				name = toGoName(strings.Join(parts[1:], "_"))
			} else {
				name = toGoName(name)
			}

			k := dir + ":" + name
			if _, exists := methodNames[k]; exists {
				for _, p := range strings.Split(strings.Trim(path, "/"), "/") {
					if !strings.ContainsAny(p, "{}") {
						name += toGoName(p)
						break
					}
				}
				if _, exists := methodNames[dir+":"+name]; exists {
					name += "V" + strings.ReplaceAll(path, "/", "_")
				}
			}
			methodNames[dir+":"+name] = true
			replaceWith := ""
			desc := item.Description
			isDep := item.Deprecated || strings.Contains(desc, "停用") || strings.Contains(desc, "弃用") || strings.Contains(desc, "废弃")
			if isDep && !item.Deprecated {
				item.Deprecated = true
			}
			if isDep {
				if idx := strings.Index(desc, "\">/"); idx > 0 {
					pathStart := idx + 2
					pathEnd := strings.Index(desc[pathStart:], "</a>")
					if pathEnd > 0 {
						replaceWith = desc[pathStart : pathStart+pathEnd]
					}
				}
			}

			// Extract important usage notes from <aside> blocks and notable sentences
			var notes []string
			asideRE := regexp.MustCompile(`<aside[^>]*>(.*?)</aside>`)
			stripRE := regexp.MustCompile(`<[^>]+>`)
			skipWords := []string{"停用", "弃用", "废弃", "过时", "关闭", "deprecated"}
			for _, m := range asideRE.FindAllStringSubmatch(desc, -1) {
				content := m[1]
				hasSkip := false
				for _, sw := range skipWords {
					if strings.Contains(content, sw) {
						hasSkip = true
						break
					}
				}
				if hasSkip {
					continue
				}
				content = stripRE.ReplaceAllString(content, "")
				content = strings.TrimSpace(content)
				content = sanitizeComment(content)
				if len(content) > 15 && !containsAny(content, notes) {
					notes = append(notes, content)
				}
			}
			// Also extract notable sentences for limits: look for specific patterns
			limitPatterns := []string{"每30秒", "不能更新超过", "最多可", "每分钟", "每天"}
			for _, pat := range limitPatterns {
				idx := strings.Index(desc, pat)
				if idx < 0 {
					continue
				}
				// Find sentence containing this pattern
				sentenceStart := 0
				if prev := strings.LastIndex(desc[:idx], "。"); prev > 0 {
					sentenceStart = prev + 3
				}
				if newline := strings.LastIndex(desc[:idx], "\n"); newline > sentenceStart {
					sentenceStart = newline + 1
				}
				sentenceEnd := strings.Index(desc[idx:], "。")
				if sentenceEnd < 0 {
					sentenceEnd = strings.Index(desc[idx:], "\n")
				}
				if sentenceEnd < 0 {
					sentenceEnd = len(desc) - idx
				}
				sentence := desc[sentenceStart : idx+sentenceEnd+1]
				sentence = stripRE.ReplaceAllString(sentence, "")
				sentence = strings.TrimSpace(sentence)
				sentence = sanitizeComment(sentence)
				if len(sentence) > 15 && !containsAny(sentence, notes) {
					notes = append(notes, sentence)
				}
			}
			if len(notes) > 3 {
				notes = notes[:3]
			}

			methodPath := path
			if dir == "review" && name == "TopSku" {
				methodPath = "/v1/question/top-sku"
			}
			dirMethods[dir] = append(dirMethods[dir], Method{
				Dir: dir, Name: name, HTTPM: strings.ToUpper(httpM),
				Path: methodPath, ReqT: reqT, RespT: respT,
				Summary: item.Summary, Deprecated: item.Deprecated,
				ReplaceWith: replaceWith, Notes: notes,
			})
		}
	}

	dirAllTypes := map[string]map[string]bool{}
	for _, dir := range sortedKeys(dirDirectTypes) {
		direct := dirDirectTypes[dir]
		visited := map[string]bool{}
		var visit func(string)
		visit = func(sname string) {
			if visited[sname] {
				return
			}
			visited[sname] = true
			for _, dep := range sortedKeys(depOf[sname]) {
				visit(dep)
			}
		}
		for _, s := range sortedKeys(direct) {
			visit(s)
		}
		dirAllTypes[dir] = visited
	}

	for _, dir := range sortedKeys(dirMethods) {
		methods := dirMethods[dir]
		dp := filepath.Join(dir)
		os.MkdirAll(dp, 0755)
		layout := readGeneratedLayout(dp)
		orderByExisting(methods, func(m Method) string { return m.Name }, layout.methods)

		dlines := []string{fmt.Sprintf("package %s", dir), ""}
		typeCount := 0
		dirGenned := map[string]bool{}
		dirGoNames := map[string]string{}
		enumTypeGenerated = map[string]bool{}
		allGeneratedTypes = map[string]bool{}
		enumNameUsed = map[string]string{}
		needsEnumImport = false

		writeType := func(sname string) {
			if dirGenned[sname] {
				return
			}
			s, ok := schemas[sname]
			if !ok {
				return
			}
			gn := cache[sname]
			if prev, exists := dirGoNames[gn]; exists && prev != sname {
				dirGenned[sname] = true
				return
			}
			dirGoNames[gn] = sname
			dirGenned[sname] = true
			if dirAllTypes[dir][sname] {
				appendType(&dlines, gn, s, cache, schemas, layout.fields[gn])
				typeCount++
			}
		}

		types := sortedKeys(dirAllTypes[dir])
		orderByExisting(types, func(sname string) string { return cache[sname] }, layout.types)
		for _, t := range types {
			writeType(t)
		}

		if needsEnumImport {
			// dlines[0] = "package X", dlines[1] = ""
			importLine := `import "github.com/QuoVadis86/go-ozon-sdk/enum"`
			dlines = append(dlines[:1], append([]string{importLine, ""}, dlines[1:]...)...)
		}
		os.WriteFile(dp+"/types.go", []byte(strings.Join(dlines, "\n")), 0644)

		var ml []string
		ml = append(ml, fmt.Sprintf("package %s", dir), "")
		imports := `"context"; "github.com/QuoVadis86/go-ozon-sdk/transport"`
		ml = append(ml, fmt.Sprintf("import (%s)", imports), "")
		ml = append(ml, "type Service struct { Client *transport.Client }", "")
		for _, m := range methods {
			if m.Summary != "" {
				ml = append(ml, fmt.Sprintf("// %s", sanitizeComment(m.Summary)))
			}
			for _, note := range m.Notes {
				ml = append(ml, fmt.Sprintf("// Note: %s", note))
			}
			if m.Deprecated {
				depMsg := "use " + m.ReplaceWith + " instead"
				if m.ReplaceWith == "" {
					depMsg = "this method is deprecated and will be removed"
				}
				if m.Summary != "" || len(m.Notes) != 0 {
					ml = append(ml, "//")
				}
				ml = append(ml, fmt.Sprintf("// Deprecated: %s", sanitizeComment(depMsg)))
			}
			fn := fmt.Sprintf("func (s *Service) %s(ctx context.Context", m.Name)
			if m.ReqT != "" {
				fn += fmt.Sprintf(", req *%s", m.ReqT)
			}
			fn += ") "
			if m.RespT != "" {
				fn += fmt.Sprintf("(*%s, error)", m.RespT)
			} else {
				fn += "error"
			}
			ml = append(ml, fn+" {")
			if m.RespT != "" {
				ml = append(ml, fmt.Sprintf("\tvar resp %s", m.RespT))
			}
			meth := "Post"
			if m.HTTPM == "GET" {
				meth = "Get"
			}
			call := fmt.Sprintf("\terr := s.Client.%s(ctx, %q", meth, m.Path)
			if m.ReqT != "" {
				if m.RespT != "" {
					call += ", req, &resp)"
				} else {
					call += ", req, nil)"
				}
			} else {
				if m.RespT != "" {
					call += ", nil, &resp)"
				} else {
					call += ", nil, nil)"
				}
			}
			ml = append(ml, call)
			ml = append(ml, "\tif err != nil {")
			if m.RespT != "" {
				ml = append(ml, "\t\treturn nil, err")
			} else {
				ml = append(ml, "\t\treturn err")
			}
			ml = append(ml, "\t}")
			if m.RespT != "" {
				ml = append(ml, "\treturn &resp, nil")
			} else {
				ml = append(ml, "\treturn nil")
			}
			ml = append(ml, "}", "")
		}
		os.WriteFile(dp+"/service.go", []byte(strings.Join(ml, "\n")), 0644)

		// Generate integration tests for ALL methods
		tlines := []string{
			fmt.Sprintf("package %s", dir), "",
			`import ("context"; "os"; "testing"; "github.com/QuoVadis86/go-ozon-sdk/transport")`, "",
			"var ctx = context.Background()", "",
			"func skipNoCreds(t *testing.T) *transport.Client {",
			`	t.Helper()`,
			`	if os.Getenv("OZON_CLIENT_ID") == "" || os.Getenv("OZON_API_KEY") == "" {`,
			`		t.Skip("set OZON_CLIENT_ID and OZON_API_KEY to run tests")`,
			"	}",
			`	return transport.New(os.Getenv("OZON_CLIENT_ID"), os.Getenv("OZON_API_KEY"), nil)`,
			"}",
			"",
		}
		skipTypes := map[string]bool{"V1Empty": true, "Polygonv1Empty": true, "CreateDiscountedRequest": true}
		for _, m := range methods {
			if skipTypes[m.RespT] || skipTypes[m.ReqT] {
				continue
			}
			testName := "Test" + m.Name
			tlines = append(tlines, fmt.Sprintf("func %s(t *testing.T) {", testName))
			tlines = append(tlines, "\tcl := skipNoCreds(t)")
			tlines = append(tlines, "\tsvc := &Service{Client: cl}")
			if m.RespT != "" {
				call := fmt.Sprintf("\tresp, err := svc.%s(ctx", m.Name)
				if m.ReqT != "" {
					call += ", &" + m.ReqT + "{}"
				}
				call += ")"
				tlines = append(tlines, call)
				tlines = append(tlines, "\tif err != nil {")
				tlines = append(tlines, fmt.Sprintf("\t\tt.Fatalf(\"%s() error: %%v\", err)", m.Name))
				tlines = append(tlines, "\t}")
				tlines = append(tlines, "\t_ = resp")
			} else {
				call := fmt.Sprintf("\terr := svc.%s(ctx", m.Name)
				if m.ReqT != "" {
					call += ", &" + m.ReqT + "{}"
				}
				call += ")"
				tlines = append(tlines, call)
				tlines = append(tlines, "\t_ = err")
			}
			tlines = append(tlines, "}", "")
		}
		// Remove the last empty line
		if len(tlines) > 0 && tlines[len(tlines)-1] == "" {
			tlines = tlines[:len(tlines)-1]
		}
		os.WriteFile(dp+"/service_test.go", []byte(strings.Join(tlines, "\n")), 0644)

		fmt.Printf("%s: %d methods, %d types\n", dir, len(methods), typeCount)
	}

	// Format all generated files
	exec.Command("go", "fmt", "./...").Run()
}
