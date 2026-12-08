package main

import "testing"

func TestBannerOnlyForHumanReadableTerminalCommands(t *testing.T) {
	cases := []struct {
		args                 []string
		stdoutTTY, stderrTTY bool
		want                 bool
	}{
		{nil, true, true, true},
		{[]string{"help"}, true, true, true},
		{[]string{"profile", "add", "shop"}, true, true, true},
		{[]string{"list", "Product"}, true, true, true},
		{[]string{"list", "--json", "Product"}, true, true, false},
		{[]string{"describe", "Product", "GetProductList"}, true, true, false},
		{[]string{"call", "Seller", "SellerInfo"}, true, true, false},
		{[]string{"version"}, true, true, false},
		{[]string{"update"}, true, true, false},
		{[]string{"help"}, false, true, false},
		{[]string{"help"}, true, false, false},
	}
	for _, tc := range cases {
		if got := shouldShowBanner(tc.args, tc.stdoutTTY, tc.stderrTTY); got != tc.want {
			t.Errorf("args %v, terminal %v/%v: banner %v, want %v", tc.args, tc.stdoutTTY, tc.stderrTTY, got, tc.want)
		}
	}
}
