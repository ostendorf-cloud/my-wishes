// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"bytes"
	"io"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
)

const (
	// maxTokenBytes bounds one token of the page. The scan ends at a longer one.
	maxTokenBytes = 1 << 20
	// maxElementBytes bounds the text kept of one element or value. A title, a price and a usable
	// address are far shorter.
	maxElementBytes = 4 << 10
)

// metaKeys are the meta tags that parse reads. No other one is kept, so a page with many keys
// cannot fill the memory.
var metaKeys = []string{
	"og:title", "og:site_name", "og:image", "og:image:secure_url",
	"og:price:amount", "og:price:currency", "product:price:amount", "product:price:currency", "title",
}

var voidElements = []string{
	"area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "source", "track", "wbr",
}

// rawElements are the elements whose content the tokenizer reads as one text.
var rawElements = []string{
	"iframe", "noembed", "noframes", "noscript", "plaintext", "script", "style", "textarea", "title", "xmp",
}

// found is what the scan of a document collected.
type found struct {
	props  map[string]string
	title  string
	jsonld [][]byte
	// The shop pages that publish no structured data name the product in elements with these IDs.
	productTitle string
	landingHires string
	landingSrc   string
	corePrice    string
	captchaForm  bool
	variant      variant
}

// element collects the text of one element, the elements inside it included.
type element struct {
	tag   string
	depth int
	text  strings.Builder
}

func (e *element) active() bool { return e.depth > 0 }

func (e *element) start(tag string) {
	e.tag, e.depth = tag, 1
	e.text.Reset()
}

func (e *element) open(tag string) {
	if e.active() && tag == e.tag {
		e.depth++
	}
}

// close reports the text when tag ends the element.
func (e *element) close(tag string) (string, bool) {
	if !e.active() || tag != e.tag {
		return "", false
	}
	e.depth--
	if e.active() {
		return "", false
	}
	return clean(e.text.String()), true
}

func (e *element) add(text []byte) {
	if e.active() {
		e.text.Write(text[:min(len(text), maxElementBytes-e.text.Len())])
	}
}

// rawText is the kind of element whose text the next token holds.
type rawText int

const (
	noText rawText = iota
	titleText
	jsonldText
	scriptText
	styleText
)

type scanner struct {
	found     found
	variantID string
	raw       rawText
	titleSet  bool
	// foreign counts the open svg and math elements, in which "<style/>" has no content.
	foreign int
	// coreDepth counts the open div elements from the price block on. It is 0 outside of one.
	coreDepth    int
	productTitle element
	price        element
}

// bounded copies the first maxElementBytes of a value, without splitting a rune. The copy lets the
// long value be freed: splitting it into words later would cost many times its size.
func bounded[T string | []byte](value T) string {
	n := min(len(value), maxElementBytes)
	for n > 0 && n < len(value) && !utf8.RuneStart(value[n]) {
		n--
	}
	return strings.Clone(string(value[:n]))
}

// scan reads the document token by token, without building its tree, whose size a hostile page can
// drive far beyond its own. Whatever ends the scan, the end of a cut page or a token over
// maxTokenBytes, what it collected until then counts.
func scan(r io.Reader, variantID string) found {
	s := scanner{found: found{props: map[string]string{}}, variantID: variantID}
	z := html.NewTokenizer(r)
	z.SetMaxBuf(maxTokenBytes)
	for {
		switch kind := z.Next(); kind {
		case html.ErrorToken:
			return s.found
		case html.StartTagToken, html.SelfClosingTagToken:
			s.startTag(z, kind == html.SelfClosingTagToken)
		case html.EndTagToken:
			name, _ := z.TagName()
			s.endTag(string(name))
		case html.TextToken:
			s.text(z.Text())
		case html.CommentToken, html.DoctypeToken:
		}
	}
}

// tagAttrs returns the first value of each attribute that the scan reads.
func tagAttrs(z *html.Tokenizer, more bool) map[string]string {
	attrs := map[string]string{}
	for more {
		var key, value []byte
		key, value, more = z.TagAttr()
		switch k := string(key); k {
		case "property", "name", "content", "type", "id", "class", "action", "data-old-hires", "src":
			if _, seen := attrs[k]; !seen {
				attrs[k] = string(value)
			}
		}
	}
	return attrs
}

func (s *scanner) startTag(z *html.Tokenizer, selfClosing bool) {
	name, more := z.TagName()
	tag := string(name)
	attrs := tagAttrs(z, more)
	s.raw = noText
	if selfClosing && s.foreign > 0 && slices.Contains(rawElements, tag) {
		z.NextIsNotRawText()
		return
	}
	s.productTitle.open(tag)
	s.price.open(tag)

	switch tag {
	case "svg", "math":
		if !selfClosing {
			s.foreign++
		}
	case "meta":
		s.meta(attrs)
	case "title":
		if !s.titleSet {
			s.raw, s.titleSet = titleText, true
		}
	case "script":
		s.raw = scriptText
		if strings.EqualFold(strings.TrimSpace(attrs["type"]), "application/ld+json") {
			s.raw = jsonldText
		}
	case "style":
		s.raw = styleText
	case "form":
		s.found.captchaForm = s.found.captchaForm || strings.Contains(attrs["action"], "validateCaptcha")
	case "div":
		if s.coreDepth > 0 {
			s.coreDepth++
		} else if strings.HasPrefix(attrs["id"], "corePrice") {
			s.coreDepth = 1
		}
	}

	if attrs["id"] == "landingImage" {
		s.found.landingHires = firstNonEmpty(s.found.landingHires, bounded(attrs["data-old-hires"]))
		s.found.landingSrc = firstNonEmpty(s.found.landingSrc, bounded(attrs["src"]))
	}
	if slices.Contains(voidElements, tag) {
		return
	}
	if attrs["id"] == "productTitle" && s.found.productTitle == "" && !s.productTitle.active() {
		s.productTitle.start(tag)
	}
	if s.coreDepth > 0 && s.found.corePrice == "" && !s.price.active() &&
		slices.Contains(strings.Fields(bounded(attrs["class"])), "a-offscreen") {
		s.price.start(tag)
	}
}

func (s *scanner) meta(attrs map[string]string) {
	key := strings.ToLower(firstNonEmpty(attrs["property"], attrs["name"]))
	if !slices.Contains(metaKeys, key) {
		return
	}
	// The first tag of a key wins. An empty title tag does not count, the next one may hold it.
	if _, seen := s.found.props[key]; !seen && (key != "title" || attrs["content"] != "") {
		s.found.props[key] = bounded(attrs["content"])
	}
}

func (s *scanner) endTag(tag string) {
	s.raw = noText
	if text, ok := s.productTitle.close(tag); ok {
		s.found.productTitle = text
	}
	if text, ok := s.price.close(tag); ok {
		s.found.corePrice = text
	}
	switch tag {
	case "svg", "math":
		s.foreign = max(s.foreign-1, 0)
	case "div":
		if s.coreDepth > 0 {
			s.coreDepth--
			// The search ends with the price block: a price further down is of another product.
			if s.coreDepth == 0 {
				s.price.depth = 0
			}
		}
	}
}

func (s *scanner) text(text []byte) {
	switch s.raw {
	case titleText:
		s.found.title = bounded(text)
	case jsonldText:
		if len(s.found.jsonld) < maxJSONLDBlocks && len(text) <= maxJSONLDBytes {
			s.found.jsonld = append(s.found.jsonld, bytes.Clone(text))
		}
		s.found.variant.read(text, s.variantID)
	case scriptText:
		s.found.variant.read(text, s.variantID)
	case styleText:
	case noText:
		s.productTitle.add(text)
		s.price.add(text)
	}
}
