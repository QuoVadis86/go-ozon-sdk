package beta

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuoVadis86/go-ozon-sdk/transport"
)

func TestMovedMethodsKeepBetaEntryPoints(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		path string
		call func(*Service) error
	}{
		{"finance balance", "/v1/finance/balance", func(s *Service) error {
			_, err := s.GetFinanceBalanceV1(ctx, &V1GetFinanceBalanceV1Request{})
			return err
		}},
		{"old realization report", "/v1/report/realization/posting/create", func(s *Service) error {
			_, err := s.CreateCompanyFinanceRealizationPostingReport(ctx, &V1CreateCompanyFinanceRealizationPostingReportRequest{})
			return err
		}},
		{"create exemplar", "/v6/fbs/posting/product/exemplar/create-or-get", func(s *Service) error {
			_, err := s.FbsPostingProductExemplarCreateOrGetV6(ctx, &V6FbsPostingProductExemplarCreateOrGetV6Request{})
			return err
		}},
		{"set exemplar", "/v6/fbs/posting/product/exemplar/set", func(s *Service) error {
			return s.FbsPostingProductExemplarSetV6(ctx, &V6FbsPostingProductExemplarSetV6Request{})
		}},
		{"exemplar status", "/v5/fbs/posting/product/exemplar/status", func(s *Service) error {
			_, err := s.FbsPostingProductExemplarStatusV5(ctx, &V5FbsPostingProductExemplarStatusV5Request{})
			return err
		}},
		{"update exemplar", "/v1/fbs/posting/product/exemplar/update", func(s *Service) error {
			return s.FbsPostingProductExemplarUpdate(ctx, &V1FbsPostingProductExemplarUpdateRequest{})
		}},
		{"validate exemplar", "/v5/fbs/posting/product/exemplar/validate", func(s *Service) error {
			_, err := s.FbsPostingProductExemplarValidateV5(ctx, &V5FbsPostingProductExemplarValidateV5Request{})
			return err
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != tc.path {
					t.Errorf("got %s %s, want POST %s", r.Method, r.URL.Path, tc.path)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{}`))
			}))
			defer server.Close()
			svc := &Service{Client: transport.New("client", "key", &transport.Options{BaseURL: server.URL})}
			if err := tc.call(svc); err != nil {
				t.Fatal(err)
			}
		})
	}
}
