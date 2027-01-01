// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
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
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("AppData", dir)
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
		t.Fatalf("%v returned %d, want %d", args, got, status)
	}
	for _, key := range []string{input, env("TOKEN")} {
		if key != "" && (strings.Contains(out.String(), key) || strings.Contains(diag.String(), key)) {
			t.Fatal("secret printed")
		}
	}
	if status != 0 {
		return diag.String()
	}
	return out.String()
}

func TestSetupProfile(t *testing.T) {
	outer := t.TempDir()
	t.Setenv("AppData", outer)
	t.Setenv("XDG_CONFIG_HOME", outer)
	setup(t)
	if dir := os.Getenv("AppData"); dir == outer || dir != os.Getenv("XDG_CONFIG_HOME") {
		t.Fatal("test setup did not isolate both config locations")
	}
}

func ownerServer(t *testing.T, key string) (string, *atomic.Int32) {
	t.Helper()
	var requests atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != "GET" || r.URL.Path != "/api/me" || r.Header.Get("Authorization") != "Bearer "+key {
			t.Error("wrong request")
		}
		_, _ = fmt.Fprint(w, `{"email":"demo@example.test"}`)
	}))
	t.Cleanup(s.Close)
	return s.URL + "/api", &requests
}

func TestEmptyContextList(t *testing.T) {
	key := setup(t)
	list := func() string {
		return runCLI(t, 0, "", "context", "list", "-o", "json")
	}
	fresh := list()
	server, _ := ownerServer(t, key)
	runCLI(t, 0, key, "context", "create", "local", "--server", server)
	runCLI(t, 0, "", "context", "delete", "local")
	empty := list()
	var cfg settings
	if fresh != empty || json.Unmarshal([]byte(fresh), &cfg) != nil || cfg.Contexts == nil || len(cfg.Contexts) != 0 || cfg.Current != "" {
		t.Errorf("expected empty context objects, got %s and %s", fresh, empty)
	}
}

func TestContextIsolation(t *testing.T) {
	key := setup(t)
	server, requests := ownerServer(t, key)
	runCLI(t, 0, key, "context", "create", "local", "--server", server)
	runCLI(t, 0, "", "whoami")
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("sent saved key elsewhere") }))
	defer other.Close()
	runCLI(t, 1, "", "whoami", "--server", other.URL)
	dir, _ := baseDir()
	path := filepath.Join(dir, "tokens", "local")
	before := requests.Load()
	want := allowOtherReaders(t, path)
	var out, diag bytes.Buffer
	status := Run([]string{"whoami"}, nil, &out, &diag, "test", "revision")
	if status != 1 || out.Len() != 0 || diag.String() != want+"\n" || requests.Load() != before {
		t.Fatal("expected local refusal of a readable key")
	}
	runCLI(t, 0, "", "context", "delete", "local")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("key retained")
	}
}

func TestImportAndDownload(t *testing.T) {
	key := setup(t)
	t.Setenv("MY_WISHES_TOKEN", key)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /wish-previews":
			_, _ = fmt.Fprintf(w, `{"shop":"shop","image_id":%q,"price_cents":25}`, id)
		case "POST /lists/" + id + "/wishes":
			var b map[string]any
			if json.NewDecoder(r.Body).Decode(&b) != nil || b["title"] != "Toy" || b["image_id"] != id || b["price_cents"] != float64(25) {
				t.Error("incorrect import")
			}
			_, _ = fmt.Fprint(w, `{"title":"Toy","unrelated":"hidden"}`)
		case "GET /images/" + id:
			w.Header().Set("Content-Type", "image/png")
			_, _ = fmt.Fprint(w, "image")
		case "GET /me":
			http.Redirect(w, r, "/unexpected", http.StatusFound)
		case "GET /lists":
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
	var outProblem, diag bytes.Buffer
	if Run([]string{"lists", "list"}, nil, &outProblem, &diag, "test", "rev") != 1 || outProblem.Len() != 0 || diag.String() != "HTTP 403 (\"forbidden\")\n" {
		t.Error("expected only HTTP status and problem code on stderr")
	}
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

func TestOwnerOperations(t *testing.T) {
	key := setup(t)
	t.Setenv("MY_WISHES_TOKEN", key)
	const (
		list    = "/lists/" + id
		wish    = "/wishes/" + id
		title   = `{"title":"Book"}`
		deleted = `"deleted":true`
	)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "upload"), []byte("pixels"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ command, method, path, body, response, want string }{
		{"lists list", "GET", "/lists", "", `{"items":[{"title":"Book"}]}`, "Book"},
		{"lists show ID", "GET", list, "", `{"wishes":[{"title":"Book"}]}`, "Book"},
		{"lists create --title Book --occasion Party --greeting Hi --event-date 2030-01-01", "POST", "/lists", `{"event_date":"2030-01-01","greeting":"Hi","occasion":"Party","title":"Book"}`, title, "Book"},
		{"lists update ID --event-date= --greeting= --archived --reserve-open=false", "PATCH", list, `{"archived":true,"event_date":"","greeting":"","reserve_open":false}`, title, "Book"},
		{"lists share ID", "POST", list + "/share", "", `{"share_token":"shared"}`, "shared"},
		{"lists unshare ID", "DELETE", list + "/share", "", title, "Book"},
		{"lists delete ID", "DELETE", list, "", "", deleted},
		{"wishes show ID", "GET", wish, "", title, "Book"},
		{"wishes create ID --title Book --price-cents 99 --currency EUR --quantity 2 --priority 1", "POST", list + "/wishes", `{"currency":"EUR","price_cents":99,"priority":1,"quantity":2,"title":"Book"}`, title, "Book"},
		{"wishes update ID --clear-price --clear-image --description= --url= --shop=", "PATCH", wish, `{"clear_image":true,"clear_price":true,"description":"","shop":"","url":""}`, title, "Book"},
		{"wishes preview https://shop.example", "POST", "/wish-previews", `{"url":"https://shop.example"}`, title, "Book"},
		{"wishes picture set ID --url https://shop.example/p", "POST", wish + "/picture-link", `{"picture_url":"https://shop.example/p"}`, title, "Book"},
		{"wishes picture set ID --file FILE", "PUT", wish + "/picture", "pixels", title, "Book"},
		{"wishes picture get ID DEST", "GET", wish + "/picture", "", "pixels", "download"},
		{"wishes picture delete ID", "DELETE", wish + "/picture", "", title, "Book"},
		{"wishes delete ID", "DELETE", wish, "", "", deleted},
		{"comments list ID", "GET", list + "/comments", "", `{"items":[{"body":"Which?"}]}`, "Which?"},
		{"comments answer ID --body Blue", "POST", "/comments/" + id + "/answers", `{"body":"Blue"}`, `{"body":"Blue"}`, "Blue"},
		{"comments delete ID", "DELETE", "/comments/" + id, "", "", deleted},
	} {
		t.Run(tc.command, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				if err != nil || r.Method != tc.method || r.URL.RequestURI() != tc.path || string(body) != tc.body || r.Header.Get("Authorization") != "Bearer "+key {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				if tc.body == "pixels" && r.Header.Get("Content-Type") != "application/octet-stream" {
					t.Error("wrong upload type")
				}
				if tc.response == "pixels" {
					w.Header().Set("Content-Type", "image/png")
				}
				_, _ = fmt.Fprint(w, tc.response)
			}))
			defer s.Close()
			dest := filepath.Join(dir, "download")
			args := strings.Fields(tc.command)
			for i, arg := range args {
				switch arg {
				case "ID":
					args[i] = id
				case "FILE":
					args[i] = filepath.Join(dir, "upload")
				case "DEST":
					args[i] = dest
				}
			}
			out := runCLI(t, 0, "", append(args, "--server", s.URL, "-o", "json")...)
			if !json.Valid([]byte(out)) || !strings.Contains(out, tc.want) {
				t.Error("unexpected output")
			}
			if tc.response == "pixels" {
				if data, err := os.ReadFile(filepath.Clean(dest)); err != nil || string(data) != "pixels" {
					t.Error("wrong download")
				}
			}
		})
	}
}

func TestExportPDF(t *testing.T) {
	key := setup(t)
	t.Setenv("MY_WISHES_TOKEN", key)
	dir := t.TempDir()
	private, shared := filepath.Join(dir, "private.pdf"), filepath.Join(dir, "shared.pdf")
	for _, tc := range []struct {
		name, path, flags, body string
		mode                    os.FileMode
	}{
		{"default", private, "", "{}", 0o600},
		{"shared", shared, "--locale de-DE --include-share-qr", `{"include_share_qr":true,"locale":"de-DE"}`, 0o600},
		{"without consent", shared, "-o json", "{}", 0o640},
		{"explicit false", private, "--locale en-US --include-share-qr=false", `{"locale":"en-US"}`, 0o640},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.mode != 0o600 && runtime.GOOS != "windows" {
				if err := os.WriteFile(tc.path, []byte("previous"), 0o600); err != nil {
					t.Fatal(err)
				}
				if err := os.Chmod(tc.path, tc.mode); err != nil {
					t.Fatal(err)
				}
			}
			pdf := []byte("%PDF-1.7\n\xff\x00" + tc.name)
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				raw, err := io.ReadAll(r.Body)
				if err != nil || r.Method != "POST" || r.URL.RequestURI() != "/lists/"+id+"/export-pdf" || r.Header.Get("Authorization") != "Bearer "+key || r.Header.Get("Content-Type") != "application/json" || string(raw) != tc.body {
					t.Error("unexpected export request")
				}
				w.Header().Set("Content-Type", "application/pdf")
				_, _ = w.Write(pdf)
			}))
			t.Cleanup(s.Close)
			t.Setenv("MY_WISHES_SERVER", s.URL)
			args := append([]string{"lists", "export-pdf", id, tc.path}, strings.Fields(tc.flags)...)
			got := runCLI(t, 0, "", args...)
			want := "file  " + tc.path + "\n"
			if tc.flags == "-o json" {
				want = fmt.Sprintf("{\"file\":%q}\n", tc.path)
			}
			if got != want {
				t.Error("unexpected path output")
			}
			if data, err := os.ReadFile(tc.path); err != nil || !bytes.Equal(data, pdf) {
				t.Error("wrong PDF contents")
			}
			if runtime.GOOS != "windows" {
				if info, err := os.Stat(tc.path); err != nil || info.Mode().Perm() != tc.mode {
					t.Error("wrong file permissions")
				}
			}
		})
	}
}

func TestCanceledPDFDownload(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "private.pdf")
	if err := os.WriteFile(path, []byte("private"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := download{path: path, mediaType: "application/pdf", limit: 8 << 20}
	res := &http.Response{
		Header: http.Header{"Content-Type": {"application/pdf"}},
		Body:   io.NopCloser(strings.NewReader("%PDF-1.7\n%%EOF\n")),
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := d.save(ctx, res); !errors.Is(err, context.Canceled) {
		t.Errorf("save returned %v, want context.Canceled", err)
	}
	if data, err := os.ReadFile(filepath.Clean(path)); err != nil || string(data) != "private" {
		t.Error("canceled download changed destination")
	}
}

func TestExportPDFUsage(t *testing.T) {
	key := setup(t)
	t.Setenv("MY_WISHES_TOKEN", key)
	path := filepath.Join(t.TempDir(), "private.pdf")
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"missing file", []string{id}},
		{"extra argument", []string{id, path, "extra"}},
		{"invalid UUID", []string{"bad", path}},
		{"unsupported locale", []string{id, path, "--locale", "fr-FR"}},
		{"empty locale", []string{id, path, "--locale="}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("unexpected request") }))
			t.Cleanup(s.Close)
			t.Setenv("MY_WISHES_SERVER", s.URL)
			if err := os.WriteFile(path, []byte("private"), 0o600); err != nil {
				t.Fatal(err)
			}
			runCLI(t, 2, "", append([]string{"lists", "export-pdf"}, tc.args...)...)
			if data, err := os.ReadFile(filepath.Clean(path)); err != nil || string(data) != "private" {
				t.Error("usage error changed destination")
			}
		})
	}
}

func TestExportPDFErrors(t *testing.T) {
	key := setup(t)
	t.Setenv("MY_WISHES_TOKEN", key)
	for _, tc := range []struct {
		name, media, body, want string
		status                  int
	}{
		{"problem", "application/problem+json", `{"code":"validation_failed","detail":"https://example.com/guest"}`, `HTTP 400 ("validation_failed")`, 400},
		{"media", "application/pdfx", "%PDF-1.7\n", "expected application/pdf", 200},
		{"empty", "application/pdf", "", "invalid PDF header", 200},
		{"malformed", "application/pdf", "%PDF-bad\nhttps://example.com/guest", "invalid PDF header", 200},
		{"interrupted", "application/pdf", "%PDF-1.7\n", "could not read response", 200},
		{"directory", "application/pdf", "%PDF-1.7\n", "open ", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", tc.media)
				if tc.name == "interrupted" {
					w.Header().Set("Content-Length", "100")
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			t.Cleanup(s.Close)
			t.Setenv("MY_WISHES_SERVER", s.URL)
			dir := t.TempDir()
			if tc.name == "directory" {
				if !strings.Contains(runCLI(t, 1, "", "lists", "export-pdf", id, dir), tc.want+dir) {
					t.Error("missing write error")
				}
				return
			}
			checkRejectedDownload(t, tc.want, "lists", "export-pdf", id)
		})
	}
}

func checkRejectedDownload(t *testing.T, want string, args ...string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "destination")
	for _, existing := range []bool{false, true} {
		if existing {
			if err := os.WriteFile(path, []byte("original"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if runCLI(t, 1, "", append(args, path)...) != want+"\n" {
			t.Error("unexpected download error")
		}
		data, err := os.ReadFile(filepath.Clean(path))
		if existing && (err != nil || string(data) != "original") || !existing && !os.IsNotExist(err) {
			t.Error("rejected download changed destination")
		}
	}
}

func TestDownloadLimits(t *testing.T) {
	key := setup(t)
	t.Setenv("MY_WISHES_TOKEN", key)
	for _, tc := range []struct {
		command, media string
		size           int
	}{
		{"lists export-pdf", "application/pdf", 8},
		{"images get", "image/png", 5},
		{"wishes picture get", "image/jpeg", 5},
	} {
		t.Run(tc.command, func(t *testing.T) {
			data := make([]byte, tc.size<<20)
			if tc.media == "application/pdf" {
				copy(data, "%PDF-1.7\n")
			}
			var calls atomic.Int32
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", tc.media)
				_, _ = w.Write(data)
				if calls.Add(1) > 1 {
					_, _ = w.Write([]byte{1})
				}
			}))
			t.Cleanup(s.Close)
			t.Setenv("MY_WISHES_SERVER", s.URL)
			args := append(strings.Fields(tc.command), id)
			path := filepath.Join(t.TempDir(), "exact")
			runCLI(t, 0, "", append(args, path)...)
			if got, err := os.ReadFile(filepath.Clean(path)); err != nil || !bytes.Equal(got, data) {
				t.Error("incorrect download at limit")
			}
			checkRejectedDownload(t, fmt.Sprintf("download exceeds %d MiB", tc.size), args...)
		})
	}
}

func TestMovedAPI(t *testing.T) {
	key := setup(t)
	t.Setenv("MY_WISHES_TOKEN", key)
	if hosted != "https://api.my-wishes.de" {
		t.Fatal("wrong hosted default")
	}
	for _, html := range []bool{false, true} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/me" {
				t.Error("wrong path")
			}
			if html {
				w.Header().Set("Content-Type", "text/html")
				_, _ = fmt.Fprint(w, "<html></html>")
				return
			}
			w.WriteHeader(http.StatusGone)
			_, _ = fmt.Fprint(w, `{"code":"api_moved"}`)
		}))
		t.Cleanup(srv.Close)
		diag := runCLI(t, 1, "", "whoami", "--server", srv.URL)
		if !strings.Contains(diag, hosted) || !strings.Contains(diag, "https://wishes.example.com/api") || !strings.Contains(diag, "recreate") {
			t.Fatal("missing migration instructions")
		}
	}
}
