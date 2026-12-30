// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/ostendorf-cloud/my-wishes/internal/api/gen"
)

type operation struct {
	use, method, path, fields string
	result                    any
}

const (
	wishFields = "title description url shop price-cents currency priority quantity image-id"
	listFields = "title occasion greeting event-date"
)

func (o *options) operations(root *cobra.Command) {
	lists := group(root, "lists", "Manage lists")
	wishes := group(root, "wishes", "Manage wishes")
	pictures := group(wishes, "picture", "Manage wish pictures")
	images := group(root, "images", "Download preview images")
	comments := group(root, "comments", "Manage comment threads")
	for parent, ops := range map[*cobra.Command][]operation{
		root: {{"whoami", "GET", "/me", "", new(gen.Owner)}},
		lists: {
			{"list", "GET", "/lists", "", new(gen.ListPage)},
			{"show ID", "GET", "/lists/:id", "", new(gen.ListDetail)},
			{"create", "POST", "/lists", listFields, new(gen.List)},
			{"update ID", "PATCH", "/lists/:id", listFields + " archived reserve-open", new(gen.List)},
			{"delete ID", "DELETE", "/lists/:id", "", nil},
			{"export-pdf ID FILE", "POST", "/lists/:id/export-pdf", "locale include-share-qr", nil},
			{"share ID", "POST", "/lists/:id/share", "", new(gen.List)},
			{"unshare ID", "DELETE", "/lists/:id/share", "", new(gen.List)},
		},
		wishes: {
			{"show ID", "GET", "/wishes/:id", "", new(gen.Wish)},
			{"create LIST_ID", "POST", "/lists/:id/wishes", wishFields, new(gen.Wish)},
			{"update ID", "PATCH", "/wishes/:id", wishFields + " archived clear-price clear-image", new(gen.Wish)},
			{"delete ID", "DELETE", "/wishes/:id", "", nil},
			{"preview URL", "POST", "/wish-previews", "", new(gen.WishPreview)},
			{"import LIST_ID URL", "POST", "/lists/:id/wishes", wishFields + " clear-image clear-price", new(gen.Wish)},
		},
		pictures: {
			{"set ID", "PUT", "/wishes/:id/picture", "file url", new(gen.Wish)},
			{"get ID FILE", "GET", "/wishes/:id/picture", "", nil},
			{"delete ID", "DELETE", "/wishes/:id/picture", "", new(gen.Wish)},
		},
		images: {{"get ID FILE", "GET", "/images/:id", "", nil}},
		comments: {
			{"list LIST_ID", "GET", "/lists/:id/comments", "", new(gen.CommentPage)},
			{"answer ID", "POST", "/comments/:id/answers", "body", new(gen.Answer)},
			{"delete ID", "DELETE", "/comments/:id", "", nil},
		},
	} {
		for _, op := range ops {
			cmd := &cobra.Command{Use: op.use, Short: op.method + " " + op.path, Args: exact(len(strings.Fields(op.use)) - 1), RunE: func(c *cobra.Command, args []string) error { return o.execute(c, args, op) }}
			for _, name := range strings.Fields(op.fields) {
				help := strings.ReplaceAll(name, "-", " ")
				switch name {
				case "include-share-qr":
					cmd.Flags().Bool(name, false, "Include the guest QR code for this export (default false)")
				case "locale":
					cmd.Flags().String(name, "", "Paper and language: en-US (Letter, default) or de-DE (A4)")
				case "archived", "reserve-open", "clear-price", "clear-image":
					cmd.Flags().Bool(name, false, help)
				case "price-cents", "priority", "quantity":
					cmd.Flags().Int64(name, 0, help)
				default:
					cmd.Flags().String(name, "", help)
				}
			}
			if cmd.Name() == "export-pdf" {
				cmd.Short = "Save a wish list as a PDF"
				cmd.Long = `Use a full API key to save list ID to FILE without a guest link by default.
Enable sharing first to include a QR code. Anyone with the PDF can scan
the code to open the guest link while it is valid.

New files have mode 0600 on Unix. An export overwrites an existing file
and keeps its permissions. The file field reports the path in text or JSON.`
				cmd.Example = `  my-wishes lists export-pdf "$list_id" private.pdf
  my-wishes lists export-pdf "$list_id" shared.pdf --locale de-DE --include-share-qr`
			}
			parent.AddCommand(cmd)
		}
	}
}

func group(root *cobra.Command, name, help string) *cobra.Command {
	cmd := &cobra.Command{Use: name, Short: help}
	root.AddCommand(cmd)
	return cmd
}

func (o *options) execute(c *cobra.Command, args []string, op operation) error {
	if strings.Contains(op.path, ":id") {
		id, err := uuid.Parse(args[0])
		if err != nil {
			return errUsage
		}
		op.path = strings.Replace(op.path, ":id", id.String(), 1)
	}
	fields := map[string]any{}
	c.Flags().Visit(func(f *pflag.Flag) {
		if !slices.Contains(strings.Fields(op.fields), f.Name) {
			return
		}
		name := strings.ReplaceAll(f.Name, "-", "_")
		switch f.Value.Type() {
		case "bool":
			fields[name], _ = c.Flags().GetBool(f.Name)
		case "int64":
			fields[name], _ = c.Flags().GetInt64(f.Name)
		default:
			fields[name] = f.Value.String()
		}
	})
	if op.method == "PATCH" && len(fields) == 0 {
		return errUsage
	}
	if c.Name() == "create" && !nonempty(fields["title"]) || c.Name() == "answer" && !nonempty(fields["body"]) {
		return errUsage
	}
	if c.Name() == "set" && nonempty(fields["url"]) == nonempty(fields["file"]) {
		return errUsage
	}
	var body any
	if c.Name() == "export-pdf" {
		input := gen.ExportListPdfJSONBody{}
		if value, ok := fields["locale"].(string); ok {
			locale := gen.ExportListPdfJSONBodyLocale(value)
			if !locale.Valid() {
				return errUsage
			}
			input.Locale = &locale
		}
		if qr, _ := fields["include_share_qr"].(bool); qr {
			input.IncludeShareQr = &qr
		}
		body = input
		op.result = download{path: args[1], mediaType: "application/pdf", limit: 8 << 20}
	} else if len(fields) > 0 {
		body = fields
	}
	a, err := o.connect(c, false)
	if err != nil {
		return err
	}
	switch c.Name() {
	case "preview":
		body = gen.WishPreviewInput{Url: args[0]}
	case "import":
		body, err = a.prepare(c, args[1], fields)
	case "get":
		op.result = download{path: args[1], mediaType: "image/*", limit: 5 << 20}
	case "set":
		if nonempty(fields["url"]) {
			op.method = "POST"
			op.path += "-link"
			body = gen.WishPictureLink{PictureUrl: fields["url"].(string)}
		} else {
			body, err = picture(fields["file"].(string))
		}
	}
	if err != nil {
		return err
	}
	if err = a.request(c, op.method, op.path, body, op.result); err != nil {
		return err
	}
	if d, ok := op.result.(download); ok {
		return o.print(c, map[string]string{"file": d.path})
	}
	if op.result == nil {
		return o.print(c, map[string]bool{"deleted": true})
	}
	return o.print(c, op.result)
}

func nonempty(v any) bool { s, _ := v.(string); return strings.TrimSpace(s) != "" }
func picture(path string) ([]byte, error) {
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, 5<<20+1))
	if len(data) > 5<<20 {
		return nil, errors.New("picture exceeds 5 MiB")
	}
	return data, err
}

func (a client) prepare(c *cobra.Command, link string, overrides map[string]any) (any, error) {
	var p gen.WishPreview
	if err := a.request(c, "POST", "/wish-previews", gen.WishPreviewInput{Url: link}, &p); err != nil {
		return nil, err
	}
	fields := map[string]any{"title": p.Title, "url": first(p.Url, link), "shop": p.Shop}
	if p.ImageId != nil {
		fields["image_id"] = p.ImageId
	}
	if p.PriceCents != nil {
		fields["price_cents"] = p.PriceCents
	}
	if p.Currency != nil {
		fields["currency"] = p.Currency
	}
	for k, v := range overrides {
		if k != "clear_image" && k != "clear_price" {
			fields[k] = v
		}
	}
	if overrides["clear_image"] == true {
		delete(fields, "image_id")
	}
	if overrides["clear_price"] == true {
		delete(fields, "price_cents")
		delete(fields, "currency")
	}
	if !nonempty(fields["title"]) {
		return nil, errors.New("preview has no title, supply --title")
	}
	return fields, nil
}
