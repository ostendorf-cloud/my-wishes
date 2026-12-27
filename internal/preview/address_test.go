// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"net/url"
	"strings"
	"testing"
)

func TestTitleFromAddress(t *testing.T) {
	t.Parallel()
	tests := []struct{ path, want string }{
		{"/Blue-Desk-Lamp/dp/B000000000", "Blue Desk Lamp"},
		{"/products/blue-desk-lamp.html", "Blue desk lamp"},
		{"/products/carry_bag+frame%20black-bk7040", "Carry bag frame black bk7040"},
		{"/shop/gr%C3%BCne-lampe", "Grüne lampe"},
		{"/shop/%C3%BCbergr%C3%B6%C3%9Fe", "Übergröße"},
		{"/Blue-Desk-Lamp/dp/B000000000/ref=sr_1_1_sspa", "Blue Desk Lamp"},
		{"/products/arctica/", "Arctica"},
		{"/d/012AbCd", ""},
		{"/p/12-34", ""},
		{"/p/ab", ""},
		{"/item/4711.html", ""},
		{"/", ""},
		{"", ""},
		{"/a%00b-lamp", "A b lamp"},
		{"/" + strings.Repeat("ab-", 100), "A" + strings.Repeat("ab ", 100)[1:200]},
	}
	for _, tt := range tests {
		u, err := url.Parse("https://shop.example" + tt.path)
		if err != nil {
			t.Fatal(err)
		}
		if got := titleFromAddress(u); got != tt.want {
			t.Errorf("titleFromAddress(%q) = %q, want %q", tt.path, got, tt.want)
		}
	}
}
