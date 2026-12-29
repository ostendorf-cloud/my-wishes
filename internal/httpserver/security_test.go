// SPDX-License-Identifier: Apache-2.0

package httpserver

import (
	"slices"
	"testing"

	"github.com/ostendorf-cloud/my-wishes/internal/api/gen"
)

func TestOwnerSecurityAlternatives(t *testing.T) {
	spec, err := gen.GetSpec()
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		n := 0
		requirements := securityOf(spec)
		for path, item := range spec.Paths.Map() {
			for method, op := range item.Operations() {
				req := requirements[op.OperationID]
				if req.invalid {
					t.Errorf("unknown security %s", path)
				}
				if req.bearer {
					n++
					switch path {
					case "/me", "/lists", "/lists/{list_id}", "/lists/{list_id}/share", "/lists/{list_id}/wishes", "/lists/{list_id}/comments", "/wishes/{wish_id}", "/wishes/{wish_id}/picture", "/wishes/{wish_id}/picture-link", "/comments/{comment_id}", "/comments/{comment_id}/answers", "/wish-previews", "/images/{image_id}":
					default:
						t.Errorf("unexpected bearer on %s", path)
					}
					if !req.session || req.csrf != (method != "GET") {
						t.Errorf("cookie security %s %s", method, path)
					}
					slices.Reverse(*op.Security)
				}
			}
		}
		if n != 21 {
			t.Fatalf("got %d bearer routes", n)
		}
	}
}
