// SPDX-License-Identifier: Apache-2.0

package metrics_test

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/ostendorf-cloud/my-wishes/internal/metrics"
)

func TestReadmeCounters(t *testing.T) {
	t.Parallel()
	registry := prometheus.NewRegistry()
	metrics.New(registry)
	families, err := registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	var registered, results []string
	for _, family := range families {
		registered = append(registered, family.GetName())
		for _, sample := range family.GetMetric() {
			if sample.GetCounter().GetValue() != 0 {
				t.Errorf("%s is nonzero at startup", family.GetName())
			}
			for _, label := range sample.GetLabel() {
				if family.GetName() != "my_wishes_wish_previews_total" || label.GetName() != "result" {
					t.Errorf("unexpected label %s on %s", label.GetName(), family.GetName())
				}
				results = append(results, label.GetValue())
			}
		}
	}
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	documented := regexp.MustCompile(`\bmy_wishes_[a-z0-9_]+_total\b`).FindAllString(string(readme), -1)
	slices.Sort(documented)
	slices.Sort(registered)
	if diff := cmp.Diff(registered, documented); diff != "" {
		t.Errorf("counters (-registered +README):\n%s", diff)
	}
	_, row, found := strings.Cut(string(readme), "`my_wishes_wish_previews_total`")
	row, _, _ = strings.Cut(row, "\n")
	_, values, labeled := strings.Cut(row, "`result`")
	if !found || !labeled || len(results) == 0 {
		t.Fatal("missing preview results in README or startup metrics")
	}
	var listed []string
	for _, match := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(values, -1) {
		listed = append(listed, match[1])
	}
	slices.Sort(results)
	slices.Sort(listed)
	if diff := cmp.Diff(results, listed); diff != "" {
		t.Errorf("preview results (-startup +README):\n%s", diff)
	}
}
