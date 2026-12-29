// SPDX-License-Identifier: Apache-2.0

package main

import (
	"io"
	"io/fs"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// The command tests exercise each of these outcomes.
const (
	resetSuccess = 0
	resetFailure = 1
	resetUsage   = 2
)

func TestResetPasswordReference(t *testing.T) {
	t.Setenv("MY_WISHES_DATABASE_URL", "")
	_, syntax, found := strings.Cut(usage, "server reset-password ")
	flags := regexp.MustCompile(`--[a-z-]+`).FindAllString(syntax, -1)
	if !found || len(flags) == 0 {
		t.Fatal("missing reset-password flags in usage")
	}
	for _, flag := range flags {
		t.Run(flag, func(t *testing.T) {
			if got := run([]string{"reset-password", flag, "ada@example.com"}, io.Discard, io.Discard); got != resetFailure {
				t.Errorf("%s: expected configuration failure after parsing flag, got %d", flag, got)
			}
		})
	}
	codes := []string{strconv.Itoa(resetSuccess), strconv.Itoa(resetFailure), strconv.Itoa(resetUsage)}
	for _, locale := range []struct {
		name, prefix string
	}{
		{"en", ""},
		{"de", "de/"},
	} {
		t.Run(locale.name, func(t *testing.T) {
			path := locale.prefix + "04.reference/2.reset-password-command.md"
			doc, err := fs.ReadFile(os.DirFS("../../docs"), path)
			if err != nil {
				t.Fatal(err)
			}
			var listedFlags, listedCodes []string
			for _, row := range regexp.MustCompile("(?m)^\\| `([^`]+)` \\|").FindAllStringSubmatch(string(doc), -1) {
				if strings.HasPrefix(row[1], "-") {
					listedFlags = append(listedFlags, row[1])
				} else {
					listedCodes = append(listedCodes, row[1])
				}
			}
			if diff := cmp.Diff(flags, listedFlags); diff != "" {
				t.Errorf("%s flags (-usage +reference):\n%s", path, diff)
			}
			if diff := cmp.Diff(codes, listedCodes); diff != "" {
				t.Errorf("%s exit codes (-command +reference):\n%s", path, diff)
			}
		})
	}
}
