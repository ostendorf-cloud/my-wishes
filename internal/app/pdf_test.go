// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ostendorf-cloud/my-wishes/internal/api/gen"
	"github.com/ostendorf-cloud/my-wishes/internal/listpdf"
	"github.com/ostendorf-cloud/my-wishes/internal/picture/picturetest"
)

func pdfBytes(t *testing.T, r response) []byte {
	t.Helper()
	if r.Status != 200 || r.Header.Get("Content-Type") != "application/pdf" || r.Header.Get("Cache-Control") != "no-store" || r.Header.Get("Content-Disposition") != `attachment; filename="wish-list.pdf"` || !bytes.HasPrefix(r.Body, []byte("%PDF-")) {
		t.Fatalf("invalid PDF response, status %d", r.Status)
	}
	return r.Body
}

func TestPDFBlindness(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	id := f.list.Id.String()
	path := "/lists/" + id + "/export-pdf"
	priced := f.owner.createWish(f.list, map[string]any{"title": "Bike", "price_cents": 1000, "url": "https://example.com/bike"})
	hidden := f.owner.createWish(f.list, map[string]any{"title": "Archived", "url": "https://example.com/hidden"})
	if f.owner.patch("/wishes/"+hidden.Id.String(), map[string]any{"archived": true}).Status != 200 {
		t.Fatal("archive failed")
	}
	reader := f.owner.createToken("Reader", "read")
	writer := f.owner.createToken("Writer", "write")
	args := map[string]any{"list_id": id}
	before := pdfBytes(t, f.owner.post(path, struct{}{}))
	expected, err := listpdf.Render(t.Context(), listpdf.List{Title: f.list.Title, Wishes: []listpdf.Wish{
		{Title: f.single.Title, Priority: 1},
		{Title: f.triple.Title, Priority: 1},
		{Title: priced.Title, Priority: 1, URL: priced.Url, Price: priced.PriceCents, Currency: priced.Currency},
	}}, "en-US", "")
	if err != nil || !bytes.Equal(before, expected) {
		t.Fatal("wrong content, order or archive filter")
	}
	check := func(key string) {
		t.Helper()
		res := f.env.call(key, "export_list_pdf", args)
		var wire struct{ Result sdk.CallToolResult }
		if err := json.Unmarshal(res.raw, &wire); err != nil || len(wire.Result.Content) != 1 {
			t.Fatalf("invalid resource result: %v", err)
		}
		item, ok := wire.Result.Content[0].(*sdk.EmbeddedResource)
		if !ok || item.Resource == nil || item.Resource.URI != "my-wishes://lists/"+id+"/wish-list.pdf" || item.Resource.MIMEType != "application/pdf" || !bytes.Equal(item.Resource.Blob, before) {
			t.Fatal("unexpected PDF resource")
		}
	}
	check(reader.Token)
	bad := f.env.call(reader.Token, "export_list_pdf", map[string]any{"list_id": id, "include_share_qr": true})
	if bad.Error != nil || !bad.Result.IsError || len(bad.Result.Content) != 1 || bad.Result.Content[0].Text != "invalid PDF arguments, expected list_id and optional locale" || bytes.Contains(bad.raw, []byte(`"resource"`)) {
		t.Fatal("expected only a PDF input error")
	}
	if got := f.owner.refusals(); len(got) != 1 || got[0].Tool != "export_list_pdf" || got[0].Reason != "invalid_input" || got[0].TokenId == nil || *got[0].TokenId != reader.Id {
		t.Fatal("expected one invalid input refusal for the reader")
	}
	g := f.env.client()
	f.view(t, g)
	if g.put(f.path(f.triple), map[string]any{"quantity": 2, "name": "ReserveMarker"}).Status != 200 {
		t.Fatal("reservation failed")
	}
	if g.put("/shared/"+f.token+"/wishes/"+priced.Id.String()+"/pledge", map[string]any{"amount_cents": 400, "name": "PledgeMarker"}).Status != 200 {
		t.Fatal("pledge failed")
	}
	f.comment(t, g, f.single, "CommentMarker", "AuthorMarker")
	check(reader.Token)
	check(writer.Token)
	if !bytes.Equal(before, pdfBytes(t, f.owner.post(path, struct{}{}))) {
		t.Fatal("guest activity changed PDF")
	}
}

func TestPDFConsent(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup("owner@example.com")
	list := c.createList("Gifts")
	base := "/lists/" + list.Id.String()
	path := base + "/export-pdf"
	opt := map[string]any{"include_share_qr": true}
	wantCode(t, c.post(path, opt), 400, gen.ValidationFailed)
	for range 2 {
		current := c.share(list)
		want, err := listpdf.Render(t.Context(), listpdf.List{Title: list.Title}, "en-US", origin+"/s/"+current)
		if err != nil {
			t.Fatal(err)
		}
		r := c.send("POST", path, strings.NewReader(`{"include_share_qr":true}`), "application/json", http.Header{"X-Forwarded-Host": {"other.example.com"}})
		if !bytes.Equal(pdfBytes(t, r), want) {
			t.Fatal("incorrect guest code")
		}
		if bytes.Contains(pdfBytes(t, c.post(path, struct{}{})), []byte("/Subtype /Image")) {
			t.Fatal("consent carried over")
		}
	}
	if c.delete(base+"/share").Status != 200 {
		t.Fatal("revoke failed")
	}
	wantCode(t, c.post(path, opt), 400, gen.ValidationFailed)
}

func TestPDFAccess(t *testing.T) {
	t.Parallel()
	f := newPictures(t)
	f.upload(t, picturetest.PNG(32, 16))
	path := "/lists/" + f.list.Id.String() + "/export-pdf"
	c := f.owner
	other := f.env.client()
	wantCode(t, other.post(path, struct{}{}), 401, gen.Unauthenticated)
	other.signup("other@example.com")
	wantCode(t, other.post(path, struct{}{}), 404, gen.NotFound)
	if f.store.Gets() != 0 {
		t.Fatal("read foreign picture")
	}
	c.noCSRF = true
	wantCode(t, c.post(path, struct{}{}), 403, gen.Forbidden)
	c.noCSRF = false
	c.origin = "https://other.example.com"
	wantCode(t, c.post(path, struct{}{}), 403, gen.OriginNotAllowed)
	c.origin = ""
	wantCode(t, c.post(path, map[string]any{"locale": "fr-FR"}), 400, gen.ValidationFailed)
	full := c.createToken("CLI", "full")
	key := http.Header{"Authorization": {"Bearer " + full.Token}}
	send := func(h http.Header) response {
		return other.send("POST", path, strings.NewReader("{}"), "application/json", h)
	}
	wantCode(t, send(http.Header{"Authorization": {"Bearer wrong"}}), 401, gen.Unauthenticated)
	if !bytes.Contains(pdfBytes(t, send(key)), []byte("/Subtype /Image")) {
		t.Fatal("missing uploaded picture")
	}
	other.origin = "https://other.example.com"
	wantCode(t, send(key), 403, gen.OriginNotAllowed)
	req, err := http.NewRequestWithContext(t.Context(), "POST", f.env.server.URL+"/api"+path, strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	req.Header = key
	req.Header.Set("Content-Type", "application/json")
	r, err := noRedirects.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = r.Body.Close()
	if r.StatusCode != 200 {
		t.Fatalf("without Origin: %d", r.StatusCode)
	}
	if f.env.rpc(full.Token, "tools/list", nil).Status != 401 {
		t.Fatal("full key opened MCP")
	}
}

func TestPDFSizeLimits(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup("owner@example.com")
	list := c.createList("Gifts")
	id := list.Id.String()
	path := "/lists/" + id + "/export-pdf"
	// A long printed address adds a separate PDF annotation for each line.
	item := map[string]any{"title": "Book", "url": "https://example.com/" + strings.Repeat("W", 1980)}
	for range 85 {
		c.createWish(list, item)
	}
	data := pdfBytes(t, c.post(path, struct{}{}))
	if len(data) <= 6<<20 || len(data) > 8<<20 {
		t.Fatalf("expected a PDF that fits only before base64 encoding, got %d bytes", len(data))
	}
	reader := c.createToken("Reader", "read")
	bad := e.call(reader.Token, "export_list_pdf", map[string]any{"list_id": id})
	if bad.Error != nil || !bad.Result.IsError || len(bad.Result.Content) != 1 || bad.Result.Content[0].Text != "The PDF is too large for MCP" || bytes.Contains(bad.raw, []byte(`"resource"`)) {
		t.Fatal("expected only the MCP size error")
	}
	if got := c.refusals(); len(got) != 1 || got[0].Tool != "export_list_pdf" || got[0].Reason != "limit" {
		t.Fatal("expected one size refusal")
	}
	for range 20 {
		c.createWish(list, item)
	}
	res := c.post(path, struct{}{})
	wantCode(t, res, http.StatusRequestEntityTooLarge, gen.PayloadTooLarge)
	if res.Header.Get("Content-Disposition") != "" || bytes.Contains(res.Body, []byte("%PDF-")) {
		t.Fatal("sent a partial PDF")
	}
}

func TestPDFRateLimit(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup("owner@example.com")
	id := c.createList("Gifts").Id.String()
	path := "/lists/" + id + "/export-pdf"
	reader := c.createToken("Reader", "read")
	args := map[string]any{"list_id": id}
	for range 9 {
		pdfBytes(t, c.post(path, struct{}{}))
	}
	if call := e.call(reader.Token, "export_list_pdf", args); call.Error != nil || call.Result.IsError || !bytes.Contains(call.raw, []byte(`"resource"`)) {
		t.Fatal("expected the last available export to succeed")
	}
	res := c.post(path, struct{}{})
	wantCode(t, res, http.StatusTooManyRequests, gen.RateLimited)
	if res.Header.Get("Retry-After") == "" || bytes.Contains(res.Body, []byte("%PDF-")) {
		t.Fatal("expected a retry time without a PDF")
	}
	bad := e.call(reader.Token, "export_list_pdf", args)
	if bad.Error != nil || !bad.Result.IsError || len(bad.Result.Content) != 1 || bad.Result.Content[0].Text != "Too many attempts, try again later" || bytes.Contains(bad.raw, []byte(`"resource"`)) {
		t.Fatal("expected only the MCP rate limit error")
	}
	if got := c.refusals(); len(got) != 1 || got[0].Tool != "export_list_pdf" || got[0].Reason != "limit" || got[0].TokenId == nil || *got[0].TokenId != reader.Id {
		t.Fatal("expected one rate limit refusal for the reader")
	}
	other := e.client()
	other.signup("other@example.com")
	pdfBytes(t, other.post("/lists/"+other.createList("Other").Id.String()+"/export-pdf", struct{}{}))
}
