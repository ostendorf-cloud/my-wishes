// SPDX-License-Identifier: Apache-2.0

package metrics_test

import (
	"os"
	"regexp"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/ostendorf-cloud/my-wishes/internal/metrics"
)

func TestReadmeCounters(t *testing.T) {
	t.Parallel()
	registry := prometheus.NewRegistry()
	domain := metrics.New(registry)
	// A vector only appears in Gather after its first observation.
	domain.WishPreviews.WithLabelValues("ok").Inc()
	families, err := registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	var registered []string
	for _, family := range families {
		registered = append(registered, family.GetName())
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
}
