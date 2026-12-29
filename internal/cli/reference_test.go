// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func TestCommandReferences(t *testing.T) {
	for _, locale := range []string{"", "de"} {
		path := filepath.Join("..", "..", "docs", locale, "04.reference", "4.command-line.md")
		raw, err := os.ReadFile(filepath.Clean(path))
		if err != nil {
			t.Fatal(err)
		}
		sections := strings.Split(string(raw), "\n### ")
		root := command("test", "test")
		root.InitDefaultCompletionCmd()
		root.InitDefaultHelpFlag()
		root.InitDefaultVersionFlag()
		check := func(cmd *cobra.Command, text string) {
			t.Helper()
			flags := map[string]bool{}
			for _, row := range regexp.MustCompile("(?m)^\\| `--([a-z-]+)`").FindAllStringSubmatch(text, -1) {
				flags[row[1]] = true
			}
			cmd.LocalFlags().VisitAll(func(f *pflag.Flag) {
				if f.Hidden || cmd != root && f.Name == "help" {
					return
				}
				if !flags[f.Name] {
					t.Errorf("%s missing %s --%s", path, cmd.CommandPath(), f.Name)
				}
				delete(flags, f.Name)
			})
			if len(flags) > 0 {
				t.Errorf("%s extra flags on %s: %v", path, cmd.CommandPath(), flags)
			}
		}
		check(root, sections[0])
		commands := map[string]string{}
		for _, section := range sections[1:] {
			name, _, _ := strings.Cut(section, "\n")
			commands[strings.Trim(name, "`")] = section
		}
		var walk func(*cobra.Command)
		walk = func(cmd *cobra.Command) {
			if cmd.Runnable() {
				name := strings.TrimPrefix(cmd.Parent().CommandPath()+" "+cmd.Use, "my-wishes ")
				text, ok := commands[name]
				if !ok {
					t.Errorf("%s lacks %s", path, name)
				}
				check(cmd, text)
				delete(commands, name)
			}
			for _, child := range cmd.Commands() {
				walk(child)
			}
		}
		walk(root)
		for key := range commands {
			t.Errorf("%s extra command %s", path, key)
		}
	}
}
