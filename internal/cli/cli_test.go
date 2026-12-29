// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ostendorf-cloud/my-wishes/internal/token"
)

const id = "0190b588-f2e7-7283-bb75-930b65350412"

func setup(t *testing.T) string {
	t.Helper()
	for _, k := range []string{"CONTEXT", "SERVER", "TOKEN", "TOKEN_FILE", "NO_CONFIG"} {
		t.Setenv("MY_WISHES_"+k, "")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	key, err := token.Random(32)
	if err != nil {
		t.Fatal(err)
	}
	return "wl_" + key
}

func runCLI(t *testing.T, status int, input string, args ...string) string {
	t.Helper()
	var out, diag bytes.Buffer
	got := Run(args, strings.NewReader(input), &out, &diag, "test", "revision")
	if got != status || status != 0 && out.Len() != 0 {
		t.Errorf("%v returned %d, want %d", args, got, status)
	}
	for _, key := range []string{input, env("TOKEN")} {
		if key != "" && (strings.Contains(out.String(), key) || strings.Contains(diag.String(), key)) {
			t.Fatal("secret printed")
		}
	}
	return out.String()
}

func TestContextIsolation(t *testing.T) {
	key := setup(t)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/me" || r.Header.Get("Authorization") != "Bearer "+key {
			t.Error("wrong request")
		}
		_, _ = fmt.Fprint(w, `{"email":"demo@example.test"}`)
	}))
	defer s.Close()
	runCLI(t, 0, key, "context", "create", "local", "--server", s.URL)
	runCLI(t, 0, "", "whoami")
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("sent saved key elsewhere") }))
	defer other.Close()
	runCLI(t, 1, "", "whoami", "--server", other.URL)
	dir, _ := baseDir()
	path := filepath.Join(dir, "tokens", "local")
	if err := os.Chmod(path, 0o644); err != nil { //nolint:gosec // Exercise refusal of a readable file.
		t.Fatal(err)
	}
	runCLI(t, 1, "", "whoami")
	runCLI(t, 0, "", "context", "delete", "local")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("key retained")
	}
}

func TestImportAndDownload(t *testing.T) {
	key := setup(t)
	t.Setenv("MY_WISHES_TOKEN", key)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/wish-previews":
			_, _ = fmt.Fprintf(w, `{"shop":"shop","image_id":%q,"price_cents":25}`, id)
		case "/api/lists/" + id + "/wishes":
			var b map[string]any
			if json.NewDecoder(r.Body).Decode(&b) != nil || b["title"] != "Toy" || b["image_id"] != id || b["price_cents"] != float64(25) {
				t.Error("incorrect import")
			}
			_, _ = fmt.Fprint(w, `{"title":"Toy","unrelated":"hidden"}`)
		case "/api/images/" + id:
			w.Header().Set("Content-Type", "image/png")
			_, _ = fmt.Fprint(w, "image")
		case "/api/me":
			http.Redirect(w, r, "/unexpected", http.StatusFound)
		case "/api/lists":
			w.WriteHeader(403)
			_, _ = fmt.Fprintf(w, `{"code":"forbidden","detail":%q}`, key)
		default:
			t.Error("unexpected request")
		}
	}))
	defer s.Close()
	t.Setenv("MY_WISHES_SERVER", s.URL)
	runCLI(t, 1, "", "wishes", "import", id, "https://shop.example")
	out := runCLI(t, 0, "", "wishes", "import", id, "https://shop.example", "--title", "Toy", "-o", "json")
	if !json.Valid([]byte(out)) || strings.Contains(out, "hidden") {
		t.Error("unexpected output")
	}
	file := filepath.Join(t.TempDir(), "image")
	runCLI(t, 0, "", "images", "get", id, file)
	if data, err := os.ReadFile(filepath.Clean(file)); err != nil || string(data) != "image" {
		t.Error("download failed")
	}
	runCLI(t, 1, "", "whoami")
	runCLI(t, 1, "", "lists", "list")
}

func TestCommands(t *testing.T) {
	setup(t)
	var walk func(*cobra.Command)
	walk = func(c *cobra.Command) {
		if c.HasSubCommands() {
			runCLI(t, 2, "", append(strings.Fields(c.CommandPath())[1:], "unknown-subcommand")...)
		}
		if c.Runnable() {
			runCLI(t, 2, "", append(strings.Fields(c.CommandPath())[1:], "--unknown")...)
		}
		for _, child := range c.Commands() {
			walk(child)
		}
	}
	root := command("test", "rev")
	root.InitDefaultCompletionCmd()
	walk(root)
	for _, shell := range []string{"bash", "fish", "powershell", "zsh"} {
		if runCLI(t, 0, "", "completion", shell) == "" {
			t.Error(shell)
		}
	}
	for _, v := range []string{"version", "--version"} {
		if !strings.Contains(runCLI(t, 0, "", v), "revision") {
			t.Error(v)
		}
	}
}

func TestContextReplacement(t *testing.T) {
	keyA, keyB := setup(t), setup(t)
	record := func(key string) string {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+key {
				t.Error("credential sent to wrong server")
			}
			_, _ = fmt.Fprint(w, `{"email":"demo@example.test"}`)
		}))
		t.Cleanup(s.Close)
		return s.URL
	}
	a, b := record(keyA), record(keyB)
	runCLI(t, 0, keyA, "context", "create", "home", "--server", a)
	dir, err := baseDir()
	if err != nil {
		t.Fatal(err)
	}
	cfg, release, err := lockedSettings(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	// Pause after resolving the server and before opening the saved key.
	if cfg.Contexts["home"] != a {
		t.Error("wrong initial server")
	}
	runCLI(t, 1, "", "context", "delete", "home")
	runCLI(t, 1, keyB, "context", "create", "home", "--server", b)
	runCLI(t, 1, "", "whoami")
	release()
	runCLI(t, 0, "", "whoami", "--server", a)
	runCLI(t, 0, "", "context", "delete", "home")
	runCLI(t, 0, keyB, "context", "create", "home", "--server", b)
	runCLI(t, 1, "", "whoami", "--server", a)
	runCLI(t, 0, "", "whoami", "--server", b)
}

func TestResponseStrings(t *testing.T) {
	key := setup(t)
	t.Setenv("MY_WISHES_TOKEN", key)
	for _, reflected := range []string{key, `\u0077` + key[1:]} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprintf(w, `{"title":"prefix %s suffix"}`, reflected)
		}))
		t.Setenv("MY_WISHES_SERVER", s.URL)
		for _, format := range []string{"text", "json"} {
			var out, diag bytes.Buffer
			status := Run([]string{"wishes", "show", id, "-o", format}, nil, &out, &diag, "test", "rev")
			if status != 1 || out.Len() != 0 || diag.String() != "invalid server response\n" {
				t.Error("unsafe response handling in " + format)
			}
		}
		s.Close()
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"title":"A \"book\"\n\u001b[31m","url":"https://shop.example/?a=1&b=2"}`)
	}))
	defer s.Close()
	t.Setenv("MY_WISHES_SERVER", s.URL)
	out := runCLI(t, 0, "", "wishes", "show", id)
	if !strings.Contains(out, `A "book"\n\x1b[31m`) || !strings.Contains(out, "https://shop.example/?a=1&b=2") {
		t.Error("text lost punctuation or failed to escape control characters")
	}
}

func TestServerFlag(t *testing.T) {
	key := setup(t)
	t.Setenv("MY_WISHES_TOKEN", key)
	t.Setenv("MY_WISHES_NO_CONFIG", "1")
	s := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("unexpected request") }))
	t.Setenv("MY_WISHES_SERVER", s.URL)
	runCLI(t, 2, "", "whoami", "--server", "http://example.com")
	runCLI(t, 2, "", "whoami", "--server=")
	s.Close()
	runCLI(t, 1, "", "whoami", "--server", s.URL)
}
