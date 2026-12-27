// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"bytes"
	"encoding/json"
	"net/url"
	"strconv"
)

// maxVariantPlaces bounds the places of one script that are tried for the object of the variant.
const maxVariantPlaces = 8

// variant is what the scripts of a page say about the variant that the link names. Shopify pages
// hold their variants as JSON, such as {"id":1,"name":"Shirt - Blue","price":1999}.
type variant struct {
	name string
	// cents is the price. The page names its currency elsewhere.
	cents *int64
	image string
}

// variantID is the query value "variant" of the first address that holds one of 1 to 20 digits.
func variantID(addresses ...*url.URL) string {
	for _, u := range addresses {
		if id := u.Query().Get("variant"); len(id) >= 1 && len(id) <= 20 && allDigits(id) {
			return id
		}
	}
	return ""
}

// read fills each value that is still missing from the objects of the variant in one script.
func (v *variant) read(script []byte, id string) {
	if id == "" {
		return
	}
	start := []byte(`{"id":` + id + `,`)
	for range maxVariantPlaces {
		at := bytes.Index(script, start)
		if at < 0 {
			return
		}
		v.readObject(script[at:])
		script = script[at+len(start):]
	}
}

// readObject reads the object at the start of data. Only the three values are kept, so a large
// object costs no memory beyond them. A text that is no JSON object is skipped.
func (v *variant) readObject(data []byte) {
	var object struct {
		Name          json.RawMessage `json:"name"`
		Price         json.RawMessage `json:"price"`
		FeaturedImage json.RawMessage `json:"featured_image"`
	}
	// The decoder stops after the object, whatever follows it in the script.
	if err := json.NewDecoder(bytes.NewReader(data)).Decode(&object); err != nil {
		return
	}
	var name string
	if v.name == "" && json.Unmarshal(object.Name, &name) == nil {
		v.name = clean(bounded(name))
	}
	// A whole number of cents: a string or a decimal number does not parse.
	if cents, err := strconv.ParseInt(string(object.Price), 10, 64); v.cents == nil && err == nil && cents > 0 && cents <= maxPriceCents {
		v.cents = &cents
	}
	var image struct {
		Src string `json:"src"`
	}
	if v.image == "" && json.Unmarshal(object.FeaturedImage, &image) == nil {
		v.image = bounded(image.Src)
	}
}
