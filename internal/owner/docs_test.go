// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/google/go-cmp/cmp"

	"github.com/ostendorf-cloud/my-wishes/internal/picture"
)

func TestCreateListGuideLimits(t *testing.T) {
	t.Parallel()
	spec, err := openapi3.NewLoader().LoadFromFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	schemas := spec.Components.Schemas
	password := schemas["SharedAccountRegistration"].Value.Properties["password"].Value
	title := schemas["ListCreate"].Value.Properties["title"].Value
	quantity := schemas["WishCreate"].Value.Properties["quantity"].Value
	for _, locale := range []struct {
		name, prefix string
	}{
		{"en", ""},
		{"de", "de/"},
	} {
		t.Run(locale.name, func(t *testing.T) {
			path := locale.prefix + "01.getting-started/2.create-a-list.md"
			guide, err := fs.ReadFile(os.DirFS("../../docs"), path)
			if err != nil {
				t.Fatal(err)
			}
			for _, check := range []struct {
				name, unit string
				want       []string
			}{
				{"maximum_lengths", `characters|Zeichen`, []string{fmt.Sprint(*password.MaxLength), fmt.Sprint(*title.MaxLength)}},
				{"minimum_password_length", `(?:to|bis) [0-9]+ (?:characters|Zeichen)`, []string{fmt.Sprint(password.MinLength)}},
				{"file_size", `MiB`, []string{fmt.Sprint(picture.MaxBytes >> 20)}},
				{"side_length", `pixels|Pixeln?`, []string{fmt.Sprint(picture.MaxSide)}},
				{"pixel_count", `megapixels|Megapixel`, []string{fmt.Sprint(picture.MaxPixels / 1_000_000)}},
				{"uploads", `pictures|uploads|Bildern?`, []string{fmt.Sprint(uploadLimit), fmt.Sprint(uploadLimit)}},
				{"preview_links", `links|Links`, []string{fmt.Sprint(previewLimit)}},
				{"rate_windows", `minutes|Minuten`, []string{fmt.Sprint(uploadWindow.Minutes()), fmt.Sprint(uploadWindow.Minutes()), fmt.Sprint(previewWindow.Minutes())}},
			} {
				t.Run(check.name, func(t *testing.T) {
					var got []string
					pattern := regexp.MustCompile(`([0-9]+) (?:` + check.unit + `)\b`)
					for _, match := range pattern.FindAllStringSubmatch(string(guide), -1) {
						got = append(got, match[1])
					}
					if diff := cmp.Diff(check.want, got); diff != "" {
						t.Errorf("%s %s (-source +guide):\n%s", path, check.unit, diff)
					}
				})
			}
			t.Run("quantity", func(t *testing.T) {
				// The quantity step gives the range and then the default.
				step := regexp.MustCompile(`(?m)^\d+\. (.*(?:How many|„Anzahl“).*)$`).FindStringSubmatch(string(guide))
				if step == nil {
					t.Fatalf("%s: missing quantity step", path)
				}
				limits := []string{fmt.Sprint(*quantity.Min), fmt.Sprint(*quantity.Max), fmt.Sprint(quantity.Default)}
				if diff := cmp.Diff(limits, regexp.MustCompile(`\d+`).FindAllString(step[1], -1)); diff != "" {
					t.Errorf("%s quantity (-source +guide):\n%s", path, diff)
				}
			})
		})
	}
}
