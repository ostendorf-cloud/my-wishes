// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package cli

import (
	"os"
	"testing"
)

func allowOtherReaders(t *testing.T, path string) string {
	t.Helper()
	if err := os.Chmod(path, 0o644); err != nil { //nolint:gosec // Exercise refusal of a readable file.
		t.Fatal(err)
	}
	return "use private files (0600) and directories (0700)"
}
