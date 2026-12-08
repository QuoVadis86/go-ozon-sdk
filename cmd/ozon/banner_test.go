package main

import "testing"

func TestBannerOnlyForBareInteractiveCommand(t *testing.T) {
	cases := []struct {
		args                 []string
		stdoutTTY, stderrTTY bool
		want                 bool
	}{
		{nil, true, true, true},
		{nil, false, true, false},
		{nil, true, false, false},
		{[]string{"help"}, true, true, false},
		{[]string{"-h"}, true, true, false},
		{[]string{"--help"}, true, true, false},
		{[]string{"profile", "add", "shop"}, true, true, false},
		{[]string{"list", "Product"}, true, true, false},
		{[]string{"list", "--json", "Product"}, true, true, false},
		{[]string{"describe", "Product", "GetProductList"}, true, true, false},
		{[]string{"call", "Seller", "SellerInfo"}, true, true, false},
		{[]string{"version"}, true, true, false},
		{[]string{"update"}, true, true, false},
		{[]string{"unknown"}, true, true, false},
	}
	for _, tc := range cases {
		if got := shouldShowBanner(tc.args, tc.stdoutTTY, tc.stderrTTY); got != tc.want {
			t.Errorf("args %v, terminal %v/%v: banner %v, want %v", tc.args, tc.stdoutTTY, tc.stderrTTY, got, tc.want)
		}
	}
}
