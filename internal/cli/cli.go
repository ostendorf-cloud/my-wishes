// SPDX-License-Identifier: Apache-2.0

// Package cli implements the owner command line.
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
	"unicode"

	"github.com/spf13/cobra"
)

type (
	options struct{ server, file, name, output string }
	secret  string
)

func (secret) String() string   { return "[redacted]" }
func (secret) GoString() string { return "[redacted]" }

type client struct {
	server string
	key    secret
}

var errUsage = errors.New("invalid arguments, see --help")

// Run executes one command and returns its process exit status.
func Run(args []string, in io.Reader, out, diagnostics io.Writer, version, revision string) int {
	root := command(version, revision)
	root.SetArgs(args)
	root.SetIn(in)
	root.SetOut(out)
	root.InitDefaultCompletionCmd()
	configureGroups(root)
	for _, group := range root.Commands() {
		if group.Name() == "completion" {
			for _, shell := range group.Commands() {
				shell.Args = exact(0)
			}
		}
	}
	root.SetErr(diagnostics)
	cmd, err := root.ExecuteC()
	if err == nil {
		return 0
	}
	if errors.Is(err, errUsage) || cmd == nil || !cmd.Runnable() || strings.HasPrefix(err.Error(), "unknown command") {
		_, _ = fmt.Fprintln(diagnostics, errUsage)
		return 2
	}
	_, _ = fmt.Fprintln(diagnostics, err)
	return 1
}

// Cobra prints help and succeeds on unknown subcommands of a group without a handler.
func configureGroups(c *cobra.Command) {
	if !c.HasSubCommands() {
		return
	}
	c.Args = exact(0)
	c.RunE = func(group *cobra.Command, _ []string) error { return group.Help() }
	for _, child := range c.Commands() {
		configureGroups(child)
	}
}

func command(version, revision string) *cobra.Command {
	o := new(options)
	root := &cobra.Command{Use: "my-wishes", Short: "Manage your wish lists", Version: version + " (" + revision + ")", SilenceErrors: true, SilenceUsage: true, Args: cobra.NoArgs}
	root.CompletionOptions.DisableNoDescFlag = true
	root.SetFlagErrorFunc(func(*cobra.Command, error) error { return errUsage })
	f := root.PersistentFlags()
	f.StringVar(&o.name, "context", "", "Saved context")
	f.StringVar(&o.server, "server", "", "Full API base URL (include /api on a shared host)")
	f.StringVar(&o.file, "token-file", "", "Private key file")
	f.StringVarP(&o.output, "output", "o", "text", "text or json")
	root.PersistentPreRunE = func(c *cobra.Command, _ []string) error {
		if c.Flags().Changed("server") && !allowed(o.server) {
			return errUsage
		}
		if o.output != "text" && o.output != "json" {
			return errUsage
		}
		return nil
	}
	root.AddCommand(&cobra.Command{Use: "version", Short: "Show build information", Args: exact(0), RunE: func(c *cobra.Command, _ []string) error {
		return o.print(c, map[string]string{"version": version, "revision": revision})
	}})
	o.contextCommands(root)
	o.operations(root)
	return root
}

func exact(n int) cobra.PositionalArgs {
	return func(_ *cobra.Command, args []string) error {
		if len(args) != n {
			return errUsage
		}
		return nil
	}
}

func (o *options) print(c *cobra.Command, value any) error {
	if o.output == "json" {
		return json.NewEncoder(c.OutOrStdout()).Encode(value)
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(c.OutOrStdout(), 0, 4, 2, ' ', 0)
	if err = render(w, raw, ""); err != nil {
		return err
	}
	return w.Flush()
}

func terminalText(text string) string {
	var b strings.Builder
	for _, r := range text {
		if unicode.IsPrint(r) {
			b.WriteRune(r)
		} else {
			quoted := strconv.QuoteRune(r)
			b.WriteString(quoted[1 : len(quoted)-1])
		}
	}
	return b.String()
}

func render(w io.Writer, raw json.RawMessage, indent string) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	names := make([]string, 0, len(fields))
	for k := range fields {
		names = append(names, k)
	}
	slices.Sort(names)
	for _, k := range names {
		v := fields[k]
		switch v[0] {
		case '[':
			var rows []json.RawMessage
			if err := json.Unmarshal(v, &rows); err != nil {
				return err
			}
			_, _ = fmt.Fprintf(w, "%s%s\t%d\n", indent, k, len(rows))
			for i, row := range rows {
				_, _ = fmt.Fprintf(w, "%s  [%d]\n", indent, i+1)
				if err := render(w, row, indent+"    "); err != nil {
					return err
				}
			}
		case '{':
			_, _ = fmt.Fprintf(w, "%s%s\n", indent, k)
			if err := render(w, v, indent+"  "); err != nil {
				return err
			}
		default:
			text := string(v)
			if v[0] == '"' {
				if err := json.Unmarshal(v, &text); err != nil {
					return err
				}
				text = terminalText(text)
			}
			_, _ = fmt.Fprintf(w, "%s%s\t%s\n", indent, k, text)
		}
	}
	return nil
}

type download struct {
	path, mediaType string
	limit           int64
}

var pdfHeader = regexp.MustCompile(`^%PDF-[0-9]\.[0-9][\r\n]`)

func (d download) save(ctx context.Context, res *http.Response) error {
	mediaType, _, err := mime.ParseMediaType(res.Header.Get("Content-Type"))
	if d.mediaType == "image/*" {
		if err != nil || !strings.HasPrefix(mediaType, "image/") {
			return errors.New("invalid picture response")
		}
	} else if err != nil || mediaType != d.mediaType {
		return errors.New("expected application/pdf")
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, d.limit+1))
	if err != nil {
		return errors.New("could not read response")
	}
	if int64(len(raw)) > d.limit {
		return fmt.Errorf("download exceeds %d MiB", d.limit>>20)
	}
	if d.mediaType == "application/pdf" && !pdfHeader.Match(raw) {
		return errors.New("invalid PDF header")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.WriteFile(d.path, raw, 0o600)
}

func (a client) request(c *cobra.Command, method, path string, body, result any) error {
	var data []byte
	mime := "application/json"
	if raw, ok := body.([]byte); ok {
		data = raw
		mime = "application/octet-stream"
	} else if body != nil {
		var err error
		data, err = json.Marshal(body)
		if err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(c.Context(), method, a.server+path, bytes.NewReader(data))
	if err != nil {
		return errors.New("invalid request")
	}
	if body != nil {
		req.Header.Set("Content-Type", mime)
	}
	req.Header.Set("Authorization", "Bearer "+string(a.key))
	transport := http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := transport.Do(req)
	if err != nil {
		return errors.New("request failed, check the server address and connection")
	}
	defer func() { _ = res.Body.Close() }()
	wrongBase := errors.New("use the API address as the server (https://api.my-wishes.de or https://wishes.example.com/api). Delete and recreate the old context")
	if strings.HasPrefix(strings.ToLower(res.Header.Get("Content-Type")), "text/html") {
		return wrongBase
	}
	if d, ok := result.(download); ok && res.StatusCode/100 == 2 {
		return d.save(c.Context(), res)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 32<<20))
	if err != nil {
		return errors.New("could not read response")
	}
	if bytes.HasPrefix(bytes.TrimSpace(raw), []byte("<")) {
		return wrongBase
	}
	if res.StatusCode/100 != 2 {
		var problem struct{ Code string }
		if json.Unmarshal(raw, &problem) == nil && problem.Code != "" && !strings.Contains(problem.Code, string(a.key)) {
			if problem.Code == "api_moved" {
				return wrongBase
			}
			return fmt.Errorf("HTTP %d (%q)", res.StatusCode, problem.Code)
		}
		return fmt.Errorf("HTTP %d", res.StatusCode)
	}
	if result == nil {
		return nil
	}
	if json.Unmarshal(raw, result) != nil {
		return errors.New("invalid server response")
	}
	// Normalize JSON escapes before checking values used for output or import.
	decoded, err := json.Marshal(result)
	if err != nil || bytes.Contains(decoded, []byte(a.key)) {
		return errors.New("invalid server response")
	}
	return nil
}
