// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v4"
	"golang.org/x/term"

	"github.com/ostendorf-cloud/my-wishes/internal/api/gen"
	"github.com/ostendorf-cloud/my-wishes/internal/token"
)

type settings struct {
	Current  string            `json:"current"`
	Contexts map[string]string `json:"contexts"`
}

const hosted = "https://api.my-wishes.de"

var valid = regexp.MustCompile("^[a-z0-9][a-z0-9_-]{0,62}$")

func env(name string) string { return os.Getenv("MY_WISHES_" + name) }
func first(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func baseDir() (string, error) {
	dir := first(os.Getenv("XDG_CONFIG_HOME"), filepath.Join(os.Getenv("HOME"), ".config"))
	if runtime.GOOS == "windows" {
		dir = os.Getenv("AppData")
	}
	if !filepath.IsAbs(dir) {
		return "", errors.New("missing absolute config directory")
	}
	return filepath.Join(dir, "my-wishes"), nil
}

// Keep the lock on a stable file because saving replaces config.yaml.
func lockedSettings(dir string, create bool) (settings, func(), error) {
	if err := private(dir); os.IsNotExist(err) {
		if !create {
			return emptySettings(), func() {}, nil
		}
		if err = os.MkdirAll(dir, 0o700); err != nil {
			return settings{}, nil, err
		}
		if err = secure(dir); err != nil {
			return settings{}, nil, err
		}
	} else if err != nil {
		return settings{}, nil, err
	}
	f, err := os.OpenFile(filepath.Clean(filepath.Join(dir, ".lock")), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return settings{}, nil, err
	}
	release := func() { _ = f.Close() }
	if err = lock(f); err != nil {
		release()
		return settings{}, nil, fmt.Errorf("cannot lock contexts: %w", err)
	}
	cfg, err := load(dir)
	if err != nil {
		release()
		return settings{}, nil, err
	}
	return cfg, release, nil
}

func emptySettings() settings {
	return settings{Contexts: map[string]string{}}
}

func load(dir string) (settings, error) {
	cfg := emptySettings()
	path := filepath.Join(dir, "config.yaml")
	for _, p := range []string{dir, filepath.Join(dir, "tokens"), path} {
		if err := private(p); err != nil && !os.IsNotExist(err) {
			return cfg, err
		}
	}
	data, err := os.ReadFile(filepath.Clean(path))
	if os.IsNotExist(err) {
		return cfg, nil
	}
	if err != nil || yaml.Unmarshal(data, &cfg) != nil || cfg.Contexts == nil {
		return cfg, errors.New("invalid config.yaml")
	}
	for name, server := range cfg.Contexts {
		if !valid.MatchString(name) || !filepath.IsLocal(name) || !allowed(server) {
			return cfg, errors.New("invalid context")
		}
	}
	return cfg, nil
}

func allowed(server string) bool {
	u, err := url.Parse(server)
	if err != nil || u.Hostname() == "" || u.User != nil || strings.ContainsAny(server, "?#") {
		return false
	}
	return u.Scheme == "https" || u.Scheme == "http" && (u.Hostname() == "localhost" || net.ParseIP(u.Hostname()).IsLoopback())
}

func keyInput(c *cobra.Command, path string) (secret, error) {
	if path != "" {
		if err := private(path); err != nil {
			return "", err
		}
		f, err := os.Open(filepath.Clean(path))
		if err != nil {
			return "", err
		}
		defer func() { _ = f.Close() }()
		return readKey(f)
	}
	if f, ok := c.InOrStdin().(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		_, _ = fmt.Fprint(c.ErrOrStderr(), "Full API key: ")
		b, err := term.ReadPassword(int(f.Fd()))
		_, _ = fmt.Fprintln(c.ErrOrStderr())
		if err != nil {
			return "", err
		}
		return readKey(strings.NewReader(string(b)))
	}
	return readKey(c.InOrStdin())
}

func readKey(r io.Reader) (secret, error) {
	b, err := io.ReadAll(io.LimitReader(r, 4097))
	key := strings.TrimSpace(string(b))
	suffix, ok := strings.CutPrefix(key, "wl_")
	if err != nil || len(b) > 4096 || !ok || !token.Valid(suffix, 32) {
		return "", errors.New("invalid API key")
	}
	return secret(key), nil
}

func (o *options) connect(c *cobra.Command, create bool) (client, error) {
	server := strings.TrimRight(first(o.server, env("SERVER")), "/")
	file := first(o.file, env("TOKEN_FILE"))
	raw := env("TOKEN")
	name := first(o.name, env("CONTEXT"))
	if !create && env("NO_CONFIG") != "" && name != "" {
		return client{}, errors.New("contexts disabled")
	}
	if !create && env("NO_CONFIG") == "" && (name != "" || server == "" || file == "" && raw == "") {
		dir, err := baseDir()
		if err != nil {
			return client{}, err
		}
		cfg, release, err := lockedSettings(dir, false)
		if err != nil {
			return client{}, err
		}
		defer release()
		name = first(name, cfg.Current)
		if name != "" {
			saved, ok := cfg.Contexts[name]
			if !ok {
				return client{}, errors.New("unknown context")
			}
			server = first(server, saved)
			if file == "" && raw == "" {
				if server != saved {
					return client{}, errors.New("saved key belongs to a different server")
				}
				file = filepath.Join(dir, "tokens", name)
			}
		}
	}
	server = first(server, hosted)
	if !allowed(server) {
		return client{}, errors.New("use HTTPS or loopback HTTP without credentials, query or fragment")
	}
	var key secret
	var err error
	switch {
	case file != "":
		key, err = keyInput(c, file)
	case raw != "":
		key, err = readKey(strings.NewReader(raw))
	case create:
		key, err = keyInput(c, "")
	default:
		return client{}, errors.New("run my-wishes context create NAME first")
	}
	return client{server, key}, err
}

func (o *options) contextCommands(root *cobra.Command) {
	group := &cobra.Command{Use: "context", Short: "Manage saved servers and keys"}
	root.AddCommand(group)
	for _, verb := range []string{"create", "list", "show", "use", "delete"} {
		use := verb
		n := 0
		if verb != "list" && verb != "show" {
			use += " NAME"
			n = 1
		}
		group.AddCommand(&cobra.Command{Use: use, Short: strings.ToUpper(verb[:1]) + verb[1:] + " context", Args: exact(n), RunE: o.context})
	}
}

func (o *options) context(c *cobra.Command, args []string) error {
	if env("NO_CONFIG") != "" {
		return errors.New("contexts disabled")
	}
	dir, err := baseDir()
	if err != nil {
		return err
	}
	cfg, release, err := lockedSettings(dir, c.Name() == "create")
	if err != nil {
		return err
	}
	defer release()
	if c.Name() == "list" {
		return o.print(c, cfg)
	}
	name := first(o.name, env("CONTEXT"), cfg.Current)
	if len(args) > 0 {
		name = args[0]
	}
	if !valid.MatchString(name) || !filepath.IsLocal(name) {
		return errUsage
	}
	server, exists := cfg.Contexts[name]
	path := filepath.Join(dir, "tokens", name)
	switch {
	case c.Name() == "create":
		if exists {
			return errors.New("context already exists")
		}
		a, err := o.connect(c, true)
		if err != nil {
			return err
		}
		var me gen.Owner
		if err = a.request(c, "GET", "/me", nil, &me); err != nil {
			return err
		}
		if me.Email == "" {
			return errors.New("missing owner identity")
		}
		for _, p := range []string{dir, filepath.Dir(path)} {
			if err = os.MkdirAll(p, 0o700); err != nil {
				return err
			}
			if err = secure(p); err != nil {
				return err
			}
		}
		if err = save(path, []byte(a.key), false); err != nil {
			return err
		}
		cfg.Contexts[name] = a.server
		cfg.Current = name
	case !exists:
		return errors.New("unknown context")
	default:
		switch c.Name() {
		case "show":
			return o.print(c, map[string]string{"name": name, "server": server})
		case "use":
			cfg.Current = name
		case "delete":
			if err = os.Remove(path); err != nil && !os.IsNotExist(err) {
				return err
			}
			delete(cfg.Contexts, name)
			if cfg.Current == name {
				cfg.Current = ""
			}
		}
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	if err = save(filepath.Join(dir, "config.yaml"), data, true); err != nil {
		if c.Name() == "create" {
			_ = os.Remove(path)
		}
		return err
	}
	return o.print(c, cfg)
}

func save(path string, data []byte, replace bool) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	if err = secure(f.Name()); err == nil {
		_, err = f.Write(data)
	}
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		return errors.New("cannot save private file")
	}
	if !replace {
		return os.Link(f.Name(), path)
	}
	return os.Rename(f.Name(), path)
}
