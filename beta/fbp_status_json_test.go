package beta

import (
	"encoding/json"
	"testing"
)

func TestFBPPostingStatusShapes(t *testing.T) {
	for _, tc := range []struct {
		name   string
		body   string
		text   string
		number int64
	}{
		{"current text", `{"status":"delivered","substatus":"posting_created"}`, "delivered", 0},
		{"legacy number", `{"status":42,"substatus":"posting_created"}`, "", 42},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var posting PostingV1GetFbpPostingResponsePosting
			if err := json.Unmarshal([]byte(tc.body), &posting); err != nil {
				t.Fatal(err)
			}
			if posting.StatusText != tc.text || posting.Status != tc.number || posting.Substatus != "posting_created" {
				t.Fatalf("unexpected status: text=%q number=%d substatus=%q", posting.StatusText, posting.Status, posting.Substatus)
			}
			encoded, err := json.Marshal(posting)
			if err != nil {
				t.Fatal(err)
			}
			var roundtrip PostingV1GetFbpPostingResponsePosting
			if err := json.Unmarshal(encoded, &roundtrip); err != nil {
				t.Fatal(err)
			}
			if roundtrip.StatusText != tc.text || roundtrip.Status != tc.number {
				t.Fatalf("status changed after marshal: %s", encoded)
			}
		})
	}
}
