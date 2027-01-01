// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/my-wishes/internal/cli"
)

func TestCLITracksOnlyOwnerChanges(t *testing.T) {
	f := newPledges(t)
	key := f.owner.createToken("Terminal", "full")
	t.Setenv("MY_WISHES_NO_CONFIG", "1")
	t.Setenv("MY_WISHES_CONTEXT", "")
	t.Setenv("MY_WISHES_TOKEN_FILE", "")
	t.Setenv("MY_WISHES_TOKEN", key.Token)
	t.Setenv("MY_WISHES_SERVER", f.env.server.URL+"/api")
	run := func(args ...string) string {
		t.Helper()
		var output bytes.Buffer
		if code := cli.Run(args, strings.NewReader(""), &output, io.Discard, "test", "test"); code != 0 {
			t.Fatalf("CLI failed with %d", code)
		}
		return output.String()
	}
	run("lists", "create", "--title", "New")
	show := func(format string) string { return run("lists", "show", f.list.Id.String(), "-o", format) }
	before := []string{show("text"), show("json")}
	g := f.guest(t)
	f.pledge(t, g, f.priced, 200, "Guest")
	if g.put(f.path(f.single), map[string]any{}).Status != http.StatusOK {
		t.Fatal("take failed")
	}
	for i, format := range []string{"text", "json"} {
		after := show(format)
		if !strings.Contains(after, "Bike") || after != before[i] {
			t.Errorf("guest activity changed %s output", format)
		}
	}
}

func TestOwnerKeyBoundaries(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	path := "/lists/" + f.list.Id.String()
	header := func(key string) http.Header { return http.Header{"Authorization": {"Bearer " + key}} }
	for _, scope := range []string{"read", "write"} {
		key := f.owner.createToken(scope, scope)
		for _, op := range []struct{ method, path string }{{"GET", path}, {"POST", path + "/share"}, {"DELETE", path}} {
			if f.owner.send(op.method, op.path, nil, "", header(key.Token)).Status != http.StatusUnauthorized {
				t.Fatal("assistant key opened REST")
			}
		}
	}
	full := f.owner.createToken("terminal", "full")
	if f.env.rpc(full.Token, "tools/list", nil).Status != 401 {
		t.Fatal("REST key opened MCP")
	}
	other := f.env.client()
	other.signup("other@example.com")
	otherKey := other.createToken("terminal", "full")
	if f.owner.getWith(path, header(otherKey.Token)).Status != 404 {
		t.Fatal("mixed credentials exposed a foreign list")
	}
	other.origin = "https://invalid.example"
	if other.send("DELETE", path, nil, "", header(full.Token)).Status != 403 {
		t.Fatal("foreign origin accepted")
	}
}
