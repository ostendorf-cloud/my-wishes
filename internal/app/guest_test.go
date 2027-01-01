// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/my-wishes/internal/api/gen"
)

// sharedFixture is an owner with a shared list of two wishes: one piece and three pieces.
type sharedFixture struct {
	env    *env
	owner  *client
	list   gen.List
	single gen.Wish
	triple gen.Wish
	token  string
}

func newShared(t *testing.T) sharedFixture {
	t.Helper()
	return newSharedWith(t)
}

// newSharedWith is newShared with changes to the config of the server.
func newSharedWith(t *testing.T, opts ...option) sharedFixture {
	t.Helper()
	e := newEnv(t, opts...)
	owner := e.client()
	owner.signup("ada@example.com")
	list := owner.createList("Birthday")
	return sharedFixture{
		env: e, owner: owner, list: list,
		single: owner.createWish(list, map[string]any{"title": "Book"}),
		triple: owner.createWish(list, map[string]any{"title": "Socks", "quantity": 3}),
		token:  owner.share(list),
	}
}

func (f sharedFixture) path(w gen.Wish) string {
	return "/shared/" + f.token + "/wishes/" + w.Id.String() + "/reservation"
}

func (f sharedFixture) view(t *testing.T, c *client) gen.SharedList {
	t.Helper()
	res := c.get("/shared/" + f.token)
	if res.Status != http.StatusOK {
		t.Fatalf("shared list = %d %s", res.Status, res.Body)
	}
	var l gen.SharedList
	res.decode(t, &l)
	return l
}

func find(t *testing.T, l gen.SharedList, id gen.Wish) gen.SharedWish {
	t.Helper()
	for _, w := range l.Wishes {
		if w.Id == id.Id {
			return w
		}
	}
	t.Fatalf("wish %v is not on the shared list", id.Id)
	return gen.SharedWish{}
}

func TestOpeningASharedListSetsNoCookie(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	g := f.env.client()
	for range 2 {
		l := f.view(t, g)
		if l.Title != "Birthday" || len(l.Wishes) != 2 || !l.ReserveOpen {
			t.Errorf("shared list = %+v", l)
		}
		if w := find(t, l, f.triple); w.Available != 3 || w.Mine != nil {
			t.Errorf("a fresh wish = %+v", w)
		}
	}
	if len(g.cookies) != 0 {
		t.Errorf("cookies after opening the list: %v", g.cookies)
	}
}

func TestTheFirstSavedActionOfAGuestSetsTheCookie(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	wish := "/shared/" + f.token + "/wishes/" + f.triple.Id.String()
	priced := f.owner.createWish(f.list, map[string]any{"title": "Bike", "price_cents": 10000})
	actions := map[string]struct {
		act   func(*client) response
		wish  gen.Wish
		shown func(gen.SharedWish) bool
	}{
		"reservation": {
			act:   func(c *client) response { return c.put(wish+"/reservation", map[string]any{}) },
			wish:  f.triple,
			shown: func(w gen.SharedWish) bool { return w.Mine != nil },
		},
		"comment": {
			act:   func(c *client) response { return c.post(wish+"/comments", map[string]any{"body": "Which color?"}) },
			wish:  f.triple,
			shown: func(w gen.SharedWish) bool { return len(w.Comments) > 0 },
		},
		"pledge": {
			act: func(c *client) response {
				return c.put("/shared/"+f.token+"/wishes/"+priced.Id.String()+"/pledge", map[string]any{"amount_cents": 100})
			},
			wish:  priced,
			shown: func(w gen.SharedWish) bool { return len(w.Pledges) > 0 && w.Pledges[0].Mine },
		},
	}
	for name, a := range actions {
		t.Run(name, func(t *testing.T) {
			g := f.env.client()
			res := a.act(g)
			if res.Status != http.StatusOK && res.Status != http.StatusCreated {
				t.Fatalf("first action = %d %s", res.Status, res.Body)
			}
			key, ok := g.cookies["wishlist_guest"]
			if !ok || !key.HttpOnly || key.SameSite != http.SameSiteLaxMode || key.Path != "/" || key.MaxAge != 365*24*60*60 {
				t.Fatalf("guest cookie = %+v, want one for 365 days that is HttpOnly and SameSite=Lax", key)
			}
			// A second action keeps the key.
			first := key.Value
			if res := a.act(g); len(res.Header.Values("Set-Cookie")) != 0 {
				t.Errorf("a second action sets a cookie: %v", res.Header.Values("Set-Cookie"))
			}
			if g.cookies["wishlist_guest"].Value != first {
				t.Error("the key changed")
			}
			if w := find(t, f.view(t, g), a.wish); !a.shown(w) {
				t.Errorf("the list does not show the entry as the guest's: %+v", w)
			}
		})
	}
}

func TestARefusedActionSetsNoCookie(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	if res := f.env.client().put(f.path(f.single), map[string]any{}); res.Status != http.StatusOK {
		t.Fatalf("take the book = %d %s", res.Status, res.Body)
	}
	g := f.env.client()
	base := "/shared/" + f.token + "/wishes/"
	unknown := base + uuid.NewString()
	check := func(name string, want int, res response) {
		t.Helper()
		if res.Status != want {
			t.Errorf("%s = %d %s, want %d", name, res.Status, res.Body, want)
		}
		if len(res.Header.Values("Set-Cookie")) != 0 {
			t.Errorf("%s sets a cookie: %v", name, res.Header.Values("Set-Cookie"))
		}
	}
	check("a taken wish", http.StatusConflict, g.put(f.path(f.single), map[string]any{}))
	check("an unknown wish", http.StatusNotFound, g.put(unknown+"/reservation", map[string]any{}))
	check("an unknown wish for a pledge", http.StatusNotFound, g.put(unknown+"/pledge", map[string]any{"amount_cents": 1}))
	check("an unknown wish for a comment", http.StatusNotFound, g.post(unknown+"/comments", map[string]any{"body": "?"}))
	check("an invalid reservation", http.StatusBadRequest, g.put(f.path(f.triple), map[string]any{"quantity": 0}))
	check("an invalid pledge", http.StatusBadRequest, g.put(base+f.triple.Id.String()+"/pledge", map[string]any{"amount_cents": 0}))
	check("an empty comment", http.StatusBadRequest, g.post(base+f.triple.Id.String()+"/comments", map[string]any{"body": " "}))
	check("a release without a key", http.StatusNotFound, g.delete(f.path(f.single)))
	if res := f.owner.patch("/lists/"+f.list.Id.String(), map[string]any{"reserve_open": false}); res.Status != http.StatusOK {
		t.Fatalf("close = %d", res.Status)
	}
	check("a closed list", http.StatusForbidden, g.put(f.path(f.triple), map[string]any{}))
	check("a closed list for a pledge", http.StatusForbidden, g.put(base+f.triple.Id.String()+"/pledge", map[string]any{"amount_cents": 1}))
	if len(g.cookies) != 0 {
		t.Errorf("cookies after refused actions: %v", g.cookies)
	}
}

func TestGuestReserveAndRelease(t *testing.T) {
	t.Parallel()
	f := newSharedWith(t, separateAPI)
	g := f.env.client()
	f.view(t, g)

	res := g.put(f.path(f.triple), map[string]any{"quantity": 2, "name": " Grandma "})
	if res.Status != http.StatusOK {
		t.Fatalf("reserve = %d %s", res.Status, res.Body)
	}
	var w gen.SharedWish
	res.decode(t, &w)
	if w.Available != 1 || w.Mine == nil || w.Mine.Quantity != 2 || w.Mine.Name != "Grandma" || w.Mine.State != gen.Reserved {
		t.Errorf("after reserve = %+v", w)
	}

	// A second reserve edits the first and never duplicates it.
	res = g.put(f.path(f.triple), map[string]any{"quantity": 3, "state": "bought"})
	res.decode(t, &w)
	if res.Status != http.StatusOK || w.Available != 0 || w.Mine == nil || w.Mine.Quantity != 3 || w.Mine.State != gen.Bought {
		t.Errorf("after the second reserve = %d %+v", res.Status, w)
	}
	if got := f.env.counter("my_wishes_wishes_reserved_total"); got != 1 {
		t.Errorf("reserved counter = %v: an edit is no new reservation", got)
	}

	// Another guest sees it taken, and cannot take it.
	other := f.env.client()
	if seen := find(t, f.view(t, other), f.triple); seen.Available != 0 || seen.Mine != nil {
		t.Errorf("another guest sees %+v", seen)
	}
	res = other.put(f.path(f.triple), map[string]any{"quantity": 1})
	if res.Status != http.StatusConflict || res.code(t) != gen.NotAvailable {
		t.Errorf("reserve of a taken wish = %d %s, want 409 not_available", res.Status, res.Body)
	}

	// Release by a guest who has no reservation is refused and touches nothing.
	res = other.delete(f.path(f.triple))
	if res.Status != http.StatusNotFound {
		t.Errorf("release by another key = %d %s, want 404", res.Status, res.Body)
	}
	if mine := find(t, f.view(t, g), f.triple); mine.Mine == nil || mine.Mine.Quantity != 3 {
		t.Errorf("the reservation changed after a foreign release: %+v", mine)
	}

	res = g.delete(f.path(f.triple))
	res.decode(t, &w)
	if res.Status != http.StatusOK || w.Available != 3 || w.Mine != nil {
		t.Errorf("release = %d %+v", res.Status, w)
	}
	if res := g.delete(f.path(f.triple)); res.Status != http.StatusNotFound {
		t.Errorf("a second release = %d, want 404", res.Status)
	}
}

func TestGuestsShareTheLastPieces(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	a, b := f.env.client(), f.env.client()
	f.view(t, a)
	f.view(t, b)
	if res := a.put(f.path(f.triple), map[string]any{"quantity": 2}); res.Status != http.StatusOK {
		t.Fatalf("a = %d %s", res.Status, res.Body)
	}
	if res := b.put(f.path(f.triple), map[string]any{"quantity": 2}); res.Status != http.StatusConflict {
		t.Errorf("b takes 2 of 1 left = %d, want 409", res.Status)
	}
	if res := b.put(f.path(f.triple), map[string]any{"quantity": 1}); res.Status != http.StatusOK {
		t.Errorf("b takes the last piece = %d %s", res.Status, res.Body)
	}
	// The wish of one piece goes to whoever is first.
	if res := a.put(f.path(f.single), map[string]any{}); res.Status != http.StatusOK {
		t.Errorf("a takes the book with an empty body = %d %s", res.Status, res.Body)
	}
	if res := b.put(f.path(f.single), map[string]any{}); res.Status != http.StatusConflict {
		t.Errorf("b takes the book too = %d, want 409", res.Status)
	}
}

func TestClosedListRefusesNewReservationsButAllowsRelease(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	g := f.env.client()
	f.view(t, g)
	if res := g.put(f.path(f.single), map[string]any{}); res.Status != http.StatusOK {
		t.Fatalf("reserve = %d %s", res.Status, res.Body)
	}
	if res := f.owner.patch("/lists/"+f.list.Id.String(), map[string]any{"reserve_open": false}); res.Status != http.StatusOK {
		t.Fatalf("close = %d", res.Status)
	}

	if l := f.view(t, g); l.ReserveOpen {
		t.Error("the shared list says it is open")
	}
	if res := g.put(f.path(f.triple), map[string]any{}); res.Status != http.StatusForbidden || res.code(t) != gen.ListClosed {
		t.Errorf("reserve on a closed list = %d %s, want 403 list_closed", res.Status, res.Body)
	}
	if res := g.put(f.path(f.single), map[string]any{"name": "edit"}); res.Status != http.StatusForbidden {
		t.Errorf("an edit on a closed list = %d, want 403", res.Status)
	}
	if res := g.delete(f.path(f.single)); res.Status != http.StatusOK {
		t.Errorf("release on a closed list = %d %s, want 200", res.Status, res.Body)
	}
}

func TestGuestValidationAndUnknownTargets(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	g := f.env.client()
	f.view(t, g)
	for name, body := range map[string]map[string]any{
		"no pieces":     {"quantity": 0},
		"many pieces":   {"quantity": 1000},
		"unknown state": {"state": "stolen"},
		"a long name":   {"name": string(make([]rune, 61))},
	} {
		if res := g.put(f.path(f.triple), body); res.Status != http.StatusBadRequest {
			t.Errorf("%s = %d %s, want 400", name, res.Status, res.Body)
		}
	}
	// A wish of another list or a wrong token is not found.
	otherList := f.owner.createList("Other")
	foreign := f.owner.createWish(otherList, map[string]any{"title": "Not shared"})
	if res := g.put(f.path(foreign), map[string]any{}); res.Status != http.StatusNotFound {
		t.Errorf("a wish of an unshared list = %d, want 404", res.Status)
	}
	otherToken := f.owner.share(otherList)
	if res := g.put("/shared/"+otherToken+"/wishes/"+f.single.Id.String()+"/reservation", map[string]any{}); res.Status != http.StatusNotFound {
		t.Errorf("a wish with the token of another list = %d, want 404", res.Status)
	}
	if res := g.get("/shared/does-not-exist"); res.Status != http.StatusNotFound {
		t.Errorf("an unknown token = %d, want 404", res.Status)
	}
	if res := g.put("/shared/"+f.token+"/wishes/"+f.single.Id.String()+"/reservation", map[string]any{}); res.Status != http.StatusOK {
		t.Errorf("a valid reserve = %d", res.Status)
	}
	g.origin = "https://evil.example"
	if res := g.put(f.path(f.triple), map[string]any{}); res.Status != http.StatusForbidden || res.code(t) != gen.OriginNotAllowed {
		t.Errorf("a reserve from a foreign origin = %d %s", res.Status, res.Body)
	}
}

// TestTheOwnerNeverSeesAReservation reserves as a guest and then reads everything the owner can read.
func TestTheOwnerNeverSeesAReservation(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	g := f.env.client()
	f.view(t, g)
	if res := g.put(f.path(f.triple), map[string]any{"quantity": 2, "name": "Zebediah"}); res.Status != http.StatusOK {
		t.Fatalf("reserve = %d %s", res.Status, res.Body)
	}

	for _, path := range []string{
		"/lists", "/lists/" + f.list.Id.String(), "/wishes/" + f.triple.Id.String(), "/wishes/" + f.single.Id.String(), "/me",
	} {
		res := f.owner.get(path)
		if res.Status != http.StatusOK {
			t.Fatalf("%s = %d", path, res.Status)
		}
		if contains(res.Body, "Zebediah", "reservation", "taken", "available", "bought", "mine", "guest") {
			t.Errorf("%s shows a trace of the reservation: %s", path, res.Body)
		}
	}

	// The wish of the owner is the same before and after: the same keys, the same quantity.
	var before, after map[string]any
	res := f.owner.get("/wishes/" + f.triple.Id.String())
	if err := json.Unmarshal(res.Body, &after); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(f.triple)
	if err := json.Unmarshal(raw, &before); err != nil {
		t.Fatal(err)
	}
	if after["quantity"] != before["quantity"] || len(after) != len(before) {
		t.Errorf("the wish of the owner changed: %v -> %v", before, after)
	}
}

func TestGuestSeesThePictureOfAWish(t *testing.T) {
	t.Parallel()
	p := &fakePreviewer{result: shopResult()}
	e := newEnvWith(t, p)
	owner := e.client()
	owner.signup("ada@example.com")
	list := owner.createList("Birthday")
	other := owner.createList("Name day")
	image := previewImage(t, owner)
	archivedImage := previewImage(t, owner)
	unlistedImage := previewImage(t, owner)
	otherImage := previewImage(t, owner)
	owner.createWish(list, map[string]any{"title": "Headphones", "image_id": image})
	archived := owner.createWish(list, map[string]any{"title": "Old", "image_id": archivedImage})
	owner.createWish(list, map[string]any{"title": "No picture"})
	owner.createWish(other, map[string]any{"title": "Elsewhere", "image_id": otherImage})
	owner.patch("/wishes/"+archived.Id.String(), map[string]any{"archived": true})
	shareToken := owner.share(list)
	otherToken := owner.share(other)

	g := e.client()
	res := g.get("/shared/" + shareToken)
	var shared gen.SharedList
	res.decode(t, &shared)
	if res.Status != http.StatusOK || len(shared.Wishes) != 2 {
		t.Fatalf("shared list = %d %s", res.Status, res.Body)
	}
	var raw struct {
		Wishes []map[string]any `json:"wishes"`
	}
	res.decode(t, &raw)
	for _, w := range raw.Wishes {
		if _, ok := w["image_id"]; !ok {
			t.Errorf("a shared wish has no image_id key: %v", w)
		}
	}
	if shared.Wishes[0].ImageId == nil || *shared.Wishes[0].ImageId != image || shared.Wishes[1].ImageId != nil {
		t.Errorf("image ids = %v, %v", shared.Wishes[0].ImageId, shared.Wishes[1].ImageId)
	}

	got := g.get("/shared/" + shareToken + "/images/" + image.String())
	if got.Status != http.StatusOK || got.Header.Get("Content-Type") != "image/png" || !bytes.Equal(got.Body, pngPicture) {
		t.Errorf("shared image = %d %s", got.Status, got.Header.Get("Content-Type"))
	}
	if cc := got.Header.Get("Cache-Control"); cc != "private, max-age=31536000, immutable" {
		t.Errorf("Cache-Control = %q", cc)
	}
	if got.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("the shared image lost nosniff: %v", got.Header)
	}

	for name, path := range map[string]string{
		"an image of another list":    "/shared/" + shareToken + "/images/" + otherImage.String(),
		"the list of that image":      "/shared/" + otherToken + "/images/" + image.String(),
		"an archived wish":            "/shared/" + shareToken + "/images/" + archivedImage.String(),
		"an image no wish references": "/shared/" + shareToken + "/images/" + unlistedImage.String(),
		"an unknown image":            "/shared/" + shareToken + "/images/" + uuid.NewString(),
		"an unknown token":            "/shared/nosuchtoken123/images/" + image.String(),
	} {
		if res := g.get(path); res.Status != http.StatusNotFound {
			t.Errorf("%s = %d, want 404", name, res.Status)
		}
	}

	// A list that is no longer shared hides its pictures.
	owner.delete("/lists/" + list.Id.String() + "/share")
	if res := g.get("/shared/" + shareToken + "/images/" + image.String()); res.Status != http.StatusNotFound {
		t.Errorf("an unshared list = %d, want 404", res.Status)
	}
}

func TestSharedListOmitsProfile(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	if res := f.owner.put(profilePath, map[string]string{"display_name": "Private name"}); res.Status != 200 {
		t.Fatalf("edit: %d", res.Status)
	}
	profilePicture(t, f.owner)
	res := f.env.client().get("/shared/" + f.token)
	if res.Status != 200 || !bytes.Contains(res.Body, []byte("Birthday")) {
		t.Fatal("missing public title")
	}
	for _, private := range []string{"Private name", "display_name", "picture_version", "ada@example.com"} {
		if bytes.Contains(res.Body, []byte(private)) {
			t.Errorf("shared profile field %s", private)
		}
	}
}
