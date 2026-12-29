// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"testing"

	"github.com/ostendorf-cloud/accounts-go"
)

func TestKeyChannels(t *testing.T) {
	for _, scope := range []string{"read", "write", "full", "unknown"} {
		for _, channel := range []string{"mcp", "rest", "unknown"} {
			for _, permission := range []string{"read", "write", "full"} {
				want := channel == "mcp" && permission == "read" && (scope == "read" || scope == "write") || channel == "rest" && scope == "full" && permission == "full"
				if allowKey(t.Context(), accounts.Account{}, accounts.APIKey{Scope: scope}, channel, permission) != want {
					t.Errorf("%s %s %s", scope, channel, permission)
				}
			}
		}
	}
}
