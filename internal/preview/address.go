// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"net/url"
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// fileEndings are the endings of a page that say nothing about the product.
var fileEndings = []string{".html", ".htm", ".shtml", ".php", ".asp", ".aspx", ".jsp", ".cfm"}

// titleFromAddress guesses the name of a product from the path of its address. It takes the last
// segment that holds two words with letters, else the last segment when that is one word of at least
// three letters without digits. It is empty when the path holds no name, as in a short link. A
// segment with "=" is a parameter, not a name.
func titleFromAddress(u *url.URL) string {
	var segments []string
	for _, s := range strings.Split(strings.ToValidUTF8(u.Path, ""), "/") {
		if s != "" && !strings.Contains(s, "=") {
			segments = append(segments, s)
		}
	}
	if len(segments) == 0 {
		return ""
	}
	last := len(segments) - 1
	if ending := path.Ext(segments[last]); slices.Contains(fileEndings, strings.ToLower(ending)) {
		segments[last] = strings.TrimSuffix(segments[last], ending)
	}
	for _, s := range slices.Backward(segments) {
		words := splitWords(s)
		withLetter := 0
		for _, w := range words {
			if strings.ContainsFunc(w, unicode.IsLetter) {
				withLetter++
			}
		}
		if withLetter >= 2 {
			return asTitle(words)
		}
	}
	words := splitWords(segments[last])
	if len(words) != 1 || strings.ContainsFunc(words[0], unicode.IsDigit) {
		return ""
	}
	letters := 0
	for _, r := range words[0] {
		if unicode.IsLetter(r) {
			letters++
		}
	}
	if letters < 3 {
		return ""
	}
	return asTitle(words)
}

// splitWords also splits at control characters: a title must not hold one.
func splitWords(segment string) []string {
	return strings.FieldsFunc(segment, func(r rune) bool {
		return r == '-' || r == '_' || r == '+' || unicode.IsSpace(r) || unicode.IsControl(r)
	})
}

func asTitle(words []string) string {
	title := strings.Join(words, " ")
	first, size := utf8.DecodeRuneInString(title)
	return truncate(string(unicode.ToUpper(first))+title[size:], maxTitleRunes)
}
