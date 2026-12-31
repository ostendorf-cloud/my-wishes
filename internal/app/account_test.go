// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/my-wishes/internal/api/gen"
	"github.com/ostendorf-cloud/my-wishes/internal/auth"
	"github.com/ostendorf-cloud/my-wishes/internal/config"
	"github.com/ostendorf-cloud/my-wishes/internal/db"
	"github.com/ostendorf-cloud/my-wishes/internal/picture/picturetest"
)

// ownerTables are all tables that hold something of an owner.
var ownerTables = []string{
	"owners", "owner_identities", "owner_totp", "owner_recovery_codes", "owner_sessions", "api_tokens", "mcp_refusals",
	"lists", "wishes", "wish_images", "picture_objects", "comments", "comment_answers", "reservations", "pledges",
}

func (e *env) rows() map[string]int {
	e.t.Helper()
	out := map[string]int{}
	for _, table := range ownerTables {
		out[table] = e.count("SELECT count(*) FROM " + table)
	}
	return out
}

func (c *client) deleteAccount(body any) response {
	c.env.t.Helper()
	return c.post("/me/delete", body)
}

// copy is a second browser with the same cookies, which keeps them when the first one loses its own.
func (c *client) copy() *client { return &client{env: c.env, cookies: maps.Clone(c.cookies)} }

func withPassword() map[string]any { return map[string]any{"password": password} }

func requireDeleted(t *testing.T, res response) {
	t.Helper()
	if res.Status != http.StatusNoContent || len(res.Body) != 0 {
		t.Fatalf("delete account = %d %s, want 204 without a body", res.Status, res.Body)
	}
}

// filledAccount is an owner with a shared list, two pictures, comments and two guests who took
// something.
type filledAccount struct {
	owner *client
	token string
	wish  gen.Wish
}

func fillAccount(t *testing.T, e *env, email string) filledAccount {
	t.Helper()
	owner := e.client()
	owner.signup(email)
	list := owner.createList("Birthday")
	book := owner.createWish(list, map[string]any{"title": "Book"})
	bike := owner.createWish(list, map[string]any{"title": "Bike", "price_cents": 1000})
	for _, w := range []gen.Wish{book, bike} {
		if res := owner.putRaw("/wishes/"+w.Id.String()+"/picture", octet, picturetest.PNG(2, 2)); res.Status != http.StatusOK {
			t.Fatalf("upload = %d %s", res.Status, res.Body)
		}
	}
	f := sharedFixture{env: e, owner: owner, list: list, single: book, token: owner.share(list)}

	taker, pledger := e.client(), e.client()
	f.view(t, taker)
	f.view(t, pledger)
	if res := taker.put(f.path(book), map[string]any{"quantity": 1, "name": "Grace"}); res.Status != http.StatusOK {
		t.Fatalf("reserve = %d %s", res.Status, res.Body)
	}
	pledge := "/shared/" + f.token + "/wishes/" + bike.Id.String() + "/pledge"
	if res := pledger.put(pledge, map[string]any{"amount_cents": 400, "name": "Alan"}); res.Status != http.StatusOK {
		t.Fatalf("pledge = %d %s", res.Status, res.Body)
	}
	f.comment(t, taker, book, "Which edition?", "Grace")
	f.answer(t, f.listComments(t)[0], "Any")
	return filledAccount{owner: owner, token: f.token, wish: book}
}

func TestDeleteAccountRemovesEverything(t *testing.T) {
	t.Parallel()
	store := &picturetest.Memory{}
	e := buildEnv(t, true, &fakePreviewer{result: shopResult()}, store)
	a := fillAccount(t, e, "ada@example.com")
	if res := a.owner.preview("https://shop.example/p/1"); res.Status != http.StatusOK {
		t.Fatalf("preview = %d %s", res.Status, res.Body)
	}
	token := a.owner.createToken("reader", "read")
	e.call(token.Token, "create_list", map[string]any{"title": "Refused"})
	second := e.client()
	if res := e.login(second, loginBody()); res.Status != http.StatusOK {
		t.Fatalf("second login = %d %s", res.Status, res.Body)
	}
	for table, n := range e.rows() {
		// The second factor and the provider have their own tests.
		if n == 0 && table != "owner_identities" && table != "owner_totp" && table != "owner_recovery_codes" {
			t.Fatalf("the fixture has no row in %s", table)
		}
	}

	first := a.owner.copy()
	requireDeleted(t, a.owner.deleteAccount(withPassword()))

	if len(a.owner.cookies) != 0 {
		t.Errorf("cookies left: %v", a.owner.cookies)
	}
	for name, c := range map[string]*client{"the first session": first, "the second session": second} {
		if res := c.get("/me"); res.Status != http.StatusUnauthorized {
			t.Errorf("%s = %d, want 401", name, res.Status)
		}
	}
	if res := e.rpc(token.Token, "tools/list", map[string]any{}); res.Status != http.StatusUnauthorized {
		t.Errorf("the API token = %d, want 401", res.Status)
	}
	if res := e.client().get("/shared/" + a.token); res.Status != http.StatusNotFound {
		t.Errorf("the guest link = %d, want 404", res.Status)
	}
	if keys := store.Keys(); len(keys) != 0 {
		t.Errorf("objects left in the store: %v", keys)
	}
	for table, n := range e.rows() {
		if n != 0 {
			t.Errorf("%s = %d rows, want 0", table, n)
		}
	}
	if res := e.login(e.client(), loginBody()); res.Status != http.StatusUnauthorized {
		t.Errorf("login = %d %s, want 401", res.Status, res.Body)
	}
	e.client().signup("ada@example.com")
}

func TestDeleteAccountKeepsOtherOwners(t *testing.T) {
	t.Parallel()
	store := &picturetest.Memory{}
	e := buildEnv(t, true, nil, store)
	other := fillAccount(t, e, "bob@example.com")
	rows, keys := e.rows(), store.Keys()
	a := fillAccount(t, e, "ada@example.com")

	requireDeleted(t, a.owner.deleteAccount(withPassword()))

	if got := e.rows(); !reflect.DeepEqual(got, rows) {
		t.Errorf("rows = %v, want those of the other owner %v", got, rows)
	}
	if got := store.Keys(); !reflect.DeepEqual(got, keys) {
		t.Errorf("objects = %v, want %v", got, keys)
	}
	if res := other.owner.get("/wishes/" + other.wish.Id.String() + "/picture"); res.Status != http.StatusOK {
		t.Errorf("the picture of the other owner = %d", res.Status)
	}
	if res := e.client().get("/shared/" + other.token); res.Status != http.StatusOK {
		t.Errorf("the guest link of the other owner = %d", res.Status)
	}
}

func TestDeleteAccountRefusals(t *testing.T) {
	t.Parallel()
	e := preparedEnv(t)
	c := e.client()
	c.signup(totpEmail)

	noCSRF := c.copy()
	noCSRF.noCSRF = true
	if res := e.client().deleteAccount(withPassword()); res.Status != http.StatusUnauthorized {
		t.Errorf("without a session = %d %s", res.Status, res.Body)
	}
	if res := noCSRF.deleteAccount(withPassword()); res.Status != http.StatusForbidden {
		t.Errorf("without the CSRF token = %d %s", res.Status, res.Body)
	}
	if res := c.deleteAccount(nil); res.Status != http.StatusBadRequest {
		t.Errorf("without a body = %d %s", res.Status, res.Body)
	}
	for _, body := range []map[string]any{{}, {"password": ""}, {"email": totpEmail}} {
		code, field, fieldCode := fieldOf(t, c.deleteAccount(body))
		if code != gen.ValidationFailed || field != "password" || fieldCode != gen.Required {
			t.Errorf("%v = %s %s %s, want password required", body, code, field, fieldCode)
		}
	}
	wantCode(t, c.deleteAccount(map[string]any{"password": "not the password"}), http.StatusUnauthorized, gen.Unauthenticated)

	acc := c.enableTotp()
	wantCode(t, c.deleteAccount(withPassword()), http.StatusUnauthorized, gen.TotpRequired)
	both := map[string]any{"password": password, "code": acc.code(e), "recovery_code": acc.codes[0]}
	if code, field, _ := fieldOf(t, c.deleteAccount(both)); code != gen.ValidationFailed || field != "recovery_code" {
		t.Errorf("both codes = %s %s", code, field)
	}
	for range 5 {
		wantCode(t, c.deleteAccount(map[string]any{"password": password, "code": acc.wrongCode(e)}), http.StatusUnauthorized, gen.TotpInvalid)
	}
	wantCode(t, c.deleteAccount(map[string]any{"password": password, "code": acc.code(e)}), http.StatusTooManyRequests, gen.RateLimited)

	if res := c.get("/me"); res.Status != http.StatusOK {
		t.Errorf("me = %d, want the account kept", res.Status)
	}
}

func TestDeleteAccountWithTheSecondFactor(t *testing.T) {
	t.Parallel()
	for name, factor := range map[string]func(*env, totpAccount) (string, string){
		"a code":          func(e *env, a totpAccount) (string, string) { return "code", a.code(e) },
		"a recovery code": func(_ *env, a totpAccount) (string, string) { return "recovery_code", a.codes[0] },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := preparedEnv(t)
			c := e.client()
			c.signup(totpEmail)
			field, value := factor(e, c.enableTotp())
			requireDeleted(t, c.deleteAccount(map[string]any{"password": password, field: value}))
			for table, n := range e.rows() {
				if n != 0 {
					t.Errorf("%s = %d rows, want 0", table, n)
				}
			}
		})
	}
}

// providerSignIn signs the account of the test provider in.
func providerSignIn(t *testing.T, p *fakeProvider, c *client, claims map[string]any) response {
	t.Helper()
	return signIn{sub: "sub-1", email: "Ada@Example.com", verified: true, claims: func(m map[string]any) {
		maps.Copy(m, claims)
	}}.run(t, p, c)
}

func TestDeleteAccountThroughTheProvider(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	e := preparedEnv(t, withOIDC(p), withRequired("groups", "Family"))
	member := map[string]any{"groups": []any{"Family"}}
	c := e.client()
	requireLanding(t, providerSignIn(t, p, c, member), origin+"/en-US/")
	before := requireSignedIn(t, c)
	c.createList("Birthday")

	for _, tt := range []struct {
		body map[string]any
		want gen.FieldErrorCode
	}{
		{map[string]any{}, gen.Required},
		{map[string]any{"password": password}, gen.Required},
		{map[string]any{"email": "bob@example.com"}, gen.InvalidFormat},
	} {
		code, field, fieldCode := fieldOf(t, c.deleteAccount(tt.body))
		if code != gen.ValidationFailed || field != "email" || fieldCode != tt.want {
			t.Errorf("%v = %s %s %s, want email %s", tt.body, code, field, fieldCode, tt.want)
		}
	}
	requireDeleted(t, c.deleteAccount(map[string]any{"email": "  ADA@EXAMPLE.COM "}))

	again := e.client()
	requireLanding(t, providerSignIn(t, p, again, member), origin+"/en-US/")
	if after := requireSignedIn(t, again); after.Id == before.Id {
		t.Error("the new account has the id of the deleted one")
	}
	var page gen.ListPage
	again.get("/lists").decode(t, &page)
	if len(page.Items) != 0 {
		t.Errorf("lists = %+v, want none", page.Items)
	}

	requireDeleted(t, again.deleteAccount(map[string]any{"email": "ada@example.com"}))
	requireLanding(t, providerSignIn(t, p, e.client(), nil), failure)
	if n := e.count("SELECT count(*) FROM owners"); n != 0 {
		t.Errorf("owners = %d, want 0", n)
	}
}

func TestDeleteAccountIsLimited(t *testing.T) {
	t.Parallel()
	p := newFakeProvider(t)
	limit := func(c *config.Config) { c.AuthAttempts = 3 }
	for name, tt := range map[string]struct {
		signIn func(*testing.T, *client)
		wrong  map[string]any
		right  map[string]any
	}{
		"with a password": {
			func(_ *testing.T, c *client) { c.signup("ada@example.com") },
			map[string]any{"password": "not the password"},
			withPassword(),
		},
		"through the provider": {
			func(t *testing.T, c *client) { requireLanding(t, providerSignIn(t, p, c, nil), origin+"/en-US/") },
			map[string]any{"email": "bob@example.com"},
			map[string]any{"email": "ada@example.com"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := preparedEnv(t, withOIDC(p), limit)
			c := e.client()
			tt.signIn(t, c)
			limited := false
			for range 4 {
				if res := c.deleteAccount(tt.wrong); res.Status == http.StatusTooManyRequests {
					limited = true
					break
				}
			}
			if !limited {
				t.Fatal("no attempt was limited")
			}
			wantCode(t, c.deleteAccount(tt.right), http.StatusTooManyRequests, gen.RateLimited)
			requireSignedIn(t, c)
		})
	}
}

func TestDeleteAccountWithAFailingStore(t *testing.T) {
	t.Parallel()
	store := &picturetest.Memory{}
	e := buildEnv(t, true, nil, store)
	a := fillAccount(t, e, "ada@example.com")
	store.DeleteErr = errors.New("gateway down")

	requireDeleted(t, a.owner.deleteAccount(withPassword()))
	if n := e.count("SELECT count(*) FROM owners"); n != 0 {
		t.Errorf("owners = %d, want 0", n)
	}
}

// An upload that is still open while the account is deleted must not leave its file behind. The test
// holds the change of the upload open in a transaction of its own until the deletion waits for it.
func TestDeleteAccountWaitsForAnOpenUpload(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]struct {
		sql string
		// onWish says that the statement changes the wish, and not the list.
		onWish bool
	}{
		"the first picture of a wish": {`UPDATE wishes SET image_key = $1 WHERE id = $2`, true},
		"a new wish with a picture": {`INSERT INTO wishes (id, list_id, title, image_key, created_at, updated_at)
			VALUES (gen_random_uuid(), $2, 'Late', $1, now(), now())`, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			store := &picturetest.Memory{}
			e := buildEnv(t, true, nil, store)
			c := e.client()
			c.signup("ada@example.com")
			list := c.createList("Birthday")
			wish := c.createWish(list, map[string]any{"title": "Book"})
			key := uuid.NewString()
			if err := store.Put(t.Context(), key, "image/png", picturetest.PNG(1, 1)); err != nil {
				t.Fatal(err)
			}

			tx, err := e.pool.Begin(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback(t.Context()) }()
			target := list.Id
			if change.onWish {
				target = wish.Id
			}
			if _, err := tx.Exec(t.Context(), change.sql, key, target); err != nil {
				t.Fatal(err)
			}

			done := make(chan response, 1)
			go func() { done <- c.deleteAccount(withPassword()) }()
			deadline := time.Now().Add(10 * time.Second)
			for e.count(`SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'`) == 0 {
				if time.Now().After(deadline) {
					t.Fatal("the deletion never waited for the open transaction")
				}
				time.Sleep(10 * time.Millisecond)
			}
			if err := tx.Commit(t.Context()); err != nil {
				t.Fatal(err)
			}

			requireDeleted(t, <-done)
			if keys := store.Keys(); len(keys) != 0 {
				t.Errorf("objects left in the store: %v", keys)
			}
		})
	}
}

// The answer says nothing about what a guest did.
func TestDeleteAccountAnswersTheSameForATakenWish(t *testing.T) {
	t.Parallel()
	answer := func(take bool) response {
		f := newShared(t)
		guest := f.env.client()
		f.view(t, guest)
		if take {
			if res := guest.put(f.path(f.single), map[string]any{"quantity": 1, "name": "Grace"}); res.Status != http.StatusOK {
				t.Fatalf("reserve = %d %s", res.Status, res.Body)
			}
		}
		res := f.owner.post("/v1/accounts/current/deletion", map[string]string{"current_password": password})
		if res.Status != http.StatusAccepted {
			t.Fatalf("delete: %d", res.Status)
		}
		res.Header = normalize(res.Header)
		slices.Sort(res.Header.Values("Set-Cookie"))
		res.Header.Del("X-Request-Id")
		return res
	}
	if taken, free := answer(true), answer(false); !reflect.DeepEqual(taken, free) {
		t.Errorf("answers differ: %+v and %+v", taken, free)
	}
}

func TestSharedDeletionRetriesPictureCleanup(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	f := newPictures(t)
	e := f.env
	f.upload(t, picturetest.PNG(2, 2))
	f.store.DeleteErr = errors.New("store offline")
	f.upload(t, picturetest.PNG(3, 3))
	if e.count("SELECT count(*) FROM picture_objects") != 2 {
		t.Fatal("replacement lost old object key")
	}
	if err := db.Cutover(ctx, e.dbURL, slog.New(slog.DiscardHandler), nil); err != nil {
		t.Fatal(err)
	}
	service := func() *accounts.Service {
		t.Helper()
		svc, err := auth.NewAccounts(auth.Options{DB: e.pool, Cookies: auth.Cookies{SessionTTL: time.Hour}, TOTPKey: make([]byte, 32)}, e.clock, func(context.Context, string) bool { return true })
		if err != nil {
			t.Fatal(err)
		}
		svc, err = svc.WithDeletion(accounts.DeletionConfig{Cleanup: e.app.Owner.CleanupAccount})
		if err != nil {
			t.Fatal(err)
		}
		return svc
	}
	svc := service()
	g, err := svc.Login(ctx, "ada@example.com", password)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.DeleteAccount(ctx, g.Token, g.CSRF, accounts.DeletionProof{Password: password}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Current(ctx, g.Token); !errors.Is(err, accounts.ErrUnauthorized) {
		t.Fatalf("session after acceptance: %v", err)
	}
	// A request authenticated before acceptance reaches publication after it.
	stale := auth.WithSession(ctx, auth.Session{OwnerID: g.Account.ID})
	_, err = e.app.Owner.SetWishPicture(stale, gen.SetWishPictureRequestObject{WishId: f.wish.Id, Body: bytes.NewReader(picturetest.PNG(1, 1))})
	if err == nil || len(f.store.Keys()) != 2 {
		t.Fatal("stale upload wrote an object after acceptance")
	}
	if err := svc.RunPendingDeletions(ctx); err == nil {
		t.Fatal("store failure did not defer cleanup")
	}
	if e.count("SELECT count(*) FROM picture_objects") != 2 || e.count("SELECT count(*) FROM owners") != 1 {
		t.Fatal("failed cleanup lost owner or objects")
	}
	f.store.DeleteErr = nil
	if err := f.store.Delete(ctx, f.store.Keys()[0]); err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	for range 2 {
		worker := service()
		go func() { results <- worker.RunPendingDeletions(ctx) }()
	}
	for range 2 {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	if len(f.store.Keys()) != 0 || e.count("SELECT count(*) FROM owners") != 0 || e.count("SELECT count(*) FROM accounts") != 0 {
		t.Fatal("cleanup incomplete after retry")
	}
	if err := db.Cutover(ctx, e.dbURL, slog.New(slog.DiscardHandler), nil); err != nil {
		t.Fatal(err)
	}
	if e.count("SELECT count(*) FROM accounts") != 0 {
		t.Fatal("retry restored deleted account")
	}
}

// pausePublication holds the object write while a deletion reaches the same account.
type pausePublication struct {
	picturetest.Memory
	started chan struct{}
	resume  chan struct{}
}

func (s *pausePublication) Put(ctx context.Context, key, mime string, body []byte) error {
	close(s.started)
	select {
	case <-s.resume:
		return s.Memory.Put(ctx, key, mime, body)
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestSharedDeletionWaitsForPublication(t *testing.T) {
	t.Parallel()
	for _, source := range []string{"upload", "link"} {
		t.Run(source, func(t *testing.T) {
			t.Parallel()
			store := &pausePublication{started: make(chan struct{}), resume: make(chan struct{})}
			image := picturetest.PNG(2, 2)
			e := newEnvFull(t, &fakePreviewer{picture: image}, store)
			c := e.client()
			c.signup(totpEmail)
			list := c.createList("Birthday")
			wish := c.createWish(list, map[string]any{"title": "Book"})
			path := "/wishes/" + wish.Id.String() + "/picture"
			uploader := c.copy()
			published := make(chan response, 1)
			go func() {
				if source == "link" {
					published <- uploader.post(path+"-link", map[string]string{"picture_url": pictureLink})
				} else {
					published <- uploader.putRaw(path, octet, image)
				}
			}()
			select {
			case <-store.started:
			case res := <-published:
				t.Fatalf("store was not reached: %d", res.Status)
			case <-time.After(10 * time.Second):
				t.Fatal("no publication")
			}
			accepted := make(chan response, 1)
			go func() {
				accepted <- c.post("/v1/accounts/current/deletion", map[string]string{"current_password": password})
			}()
			func() {
				defer close(store.resume)
				deadline := time.Now().Add(10 * time.Second)
				for e.count("SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND wait_event_type='Lock'") == 0 {
					select {
					case res := <-accepted:
						t.Fatalf("deletion overtook publication: %d", res.Status)
					default:
					}
					if time.Now().After(deadline) {
						t.Fatal("deletion did not wait for picture")
					}
					time.Sleep(10 * time.Millisecond)
				}
			}()
			if r := <-published; r.Status != 200 {
				t.Fatalf("publish: %d", r.Status)
			}
			if r := <-accepted; r.Status != 202 {
				t.Fatalf("accept: %d", r.Status)
			}
			browser, ok := e.app.Auth.(*auth.BrowserAccounts)
			if !ok {
				t.Fatal("missing shared accounts")
			}
			if err := browser.Accounts.RunPendingDeletions(t.Context()); err != nil {
				t.Fatal(err)
			}
			if len(store.Keys()) != 0 || e.count("SELECT count(*) FROM picture_objects") != 0 {
				t.Fatal("orphaned picture")
			}
		})
	}
}

func TestSharedDeletionRevokesAtomically(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	user := e.client()
	user.signup(totpEmail)
	const keys = "/v1/accounts/current/api-keys"
	for _, input := range []map[string]string{
		{"name": "expiry", "scope": "read", "expires_at": e.clock.Now().Add(time.Hour).Format(time.RFC3339)},
		{"name": "unknown", "scope": "admin"},
	} {
		if res := user.post(keys, input); res.Status != 403 {
			t.Fatalf("key policy: %d", res.Status)
		}
	}
	key := user.createToken("Reader", "read")
	other := user.copy()
	exec := func(sql string) {
		t.Helper()
		if _, err := e.pool.Exec(t.Context(), sql); err != nil {
			t.Fatal(err)
		}
	}
	exec("ALTER TABLE api_keys ADD CONSTRAINT force_abort CHECK (revoked_at IS NULL) NOT VALID")
	const endpoint = "/v1/accounts/current/deletion"
	proof := map[string]string{"current_password": password}
	if res := user.post(endpoint, proof); res.Status != 500 {
		t.Fatalf("forced failure: %d", res.Status)
	}
	if other.get("/me").Status != 200 || e.rpc(key.Token, "tools/list", nil).Status != 200 {
		t.Fatal("partial revocation")
	}
	exec("ALTER TABLE api_keys DROP CONSTRAINT force_abort")
	if res := user.post(endpoint, proof); res.Status != 202 {
		t.Fatalf("retry: %d", res.Status)
	}
	if other.get("/me").Status != 401 || e.rpc(key.Token, "tools/list", nil).Status != 401 {
		t.Fatal("accepted deletion left credentials usable")
	}
}

type capturedMail chan accounts.Message

func (m capturedMail) Send(_ context.Context, msg accounts.Message) error {
	if msg.Purpose != accounts.NewSignIn {
		m <- msg
	}
	return nil
}

func (m capturedMail) next(t *testing.T, purpose accounts.MailPurpose) accounts.Message {
	t.Helper()
	select {
	case msg := <-m:
		if msg.Purpose != purpose {
			t.Fatalf("unexpected mail purpose %s", msg.Purpose)
		}
		return msg
	case <-time.After(5 * time.Second):
		t.Fatal("missing mail")
	}
	return accounts.Message{}
}

func TestEmailConfirmationLimit(t *testing.T) {
	t.Parallel()
	inbox := make(capturedMail, 10)
	e := buildMailEnv(t, false, nil, nil, inbox, func(c *config.Config) {
		c.SMTP.Host = "smtp.example.org"
		c.ClientIPHeader = "X-Real-IP"
	})
	const verify = "/v1/accounts/current/email-confirmation"
	const email = "first@example.org"
	first, other := e.client(), e.client()
	first.signup(email)
	other.signup("second@example.org")
	hostile := first.copy()
	hostile.origin = "https://elsewhere.example"
	if res := hostile.post(verify, nil); res.Status != 403 {
		t.Fatalf("foreign origin: %d", res.Status)
	}
	request := func(ip string) response {
		t.Helper()
		return first.send(http.MethodPost, verify, nil, "", http.Header{"X-Real-Ip": {ip}})
	}
	for _, ip := range []string{"192.0.2.1", "198.51.100.1", "203.0.113.1"} {
		if res := request(ip); res.Status != 202 {
			t.Fatalf("confirmation: %d", res.Status)
		}
		inbox.next(t, accounts.Confirmation)
	}
	wantCode(t, request("192.0.2.2"), 429, "limited")
	if res := e.client().post("/v1/sessions", loginBody("email", email)); res.Status != 200 {
		t.Fatalf("login: %d", res.Status)
	}
	if res := other.post(verify, nil); res.Status != 202 {
		t.Fatalf("other account: %d", res.Status)
	}
	if inbox.next(t, accounts.Confirmation).Recipient != "second@example.org" {
		t.Fatal("wrong confirmation recipient")
	}
	e.app.CloseMail(time.Now().Add(5 * time.Second))
	if len(inbox) != 0 {
		t.Fatal("unexpected extra mail")
	}
}

func TestSharedDeletionByMail(t *testing.T) {
	t.Parallel()
	inbox := make(capturedMail, 10)
	store := &picturetest.Memory{}
	e := buildMailEnv(t, false, nil, store, inbox, func(c *config.Config) { c.SMTP.Host = "smtp.example.org" })
	other := fillAccount(t, e, "second@example.org")
	otherKey := other.owner.createToken("Reader", "read")
	rows, files := e.rows(), store.Keys()
	first := fillAccount(t, e, "first@example.org")
	c := first.owner
	key := c.createToken("Reader", "read")
	device := e.client()
	const deletion = "/v1/accounts/current/deletion"
	const verify = "/v1/accounts/current/email-confirmation"
	const preview = "/v1/account-deletions/preview"
	const confirm = "/v1/account-deletions/confirm"
	proof := map[string]string{"current_password": password}
	check := func(r response, status int) {
		t.Helper()
		if r.Status != status {
			t.Fatalf("status %d, want %d", r.Status, status)
		}
	}
	check(device.get(deletion), 401)
	hostile := c.copy()
	hostile.origin = "https://elsewhere.example"
	check(hostile.post(deletion, proof), 403)
	hostile.origin = origin
	hostile.noCSRF = true
	if hostile.post(deletion, proof).Status < 400 {
		t.Fatal("missing CSRF accepted")
	}
	var profile gen.Owner
	c.get("/me").decode(t, &profile)
	if profile.EmailConfirmationEnabled == nil || !*profile.EmailConfirmationEnabled {
		t.Fatal("mail option missing")
	}
	check(c.post(verify, nil), 202)
	verification := inbox.next(t, accounts.Confirmation)
	check(device.post("/v1/email-confirmations/confirm", map[string]string{"token": verification.Token}), 204)
	if c.post(deletion, map[string]string{"current_password": "wrong"}).Status < 400 {
		t.Fatal("accepted wrong password")
	}
	request := func() map[string]string {
		t.Helper()
		res := c.post(deletion, proof)
		check(res, 202)
		if !bytes.Contains(res.Body, []byte("confirmation_pending")) {
			t.Fatal("expected pending status")
		}
		msg := inbox.next(t, accounts.DeletionConfirmation)
		if msg.Recipient != "first@example.org" {
			t.Fatal("wrong recipient")
		}
		return map[string]string{"token": msg.Token}
	}
	service := e.app.Auth.(*auth.BrowserAccounts).Accounts
	rejecting, err := service.WithMail(accounts.MailConfig{Mail: inbox, Submit: func(func(context.Context)) bool { return false }})
	if err != nil {
		t.Fatal(err)
	}
	_, err = rejecting.DeleteAccount(t.Context(), c.cookies["wishlist_session"].Value, c.cookies["wishlist_csrf"].Value, accounts.DeletionProof{Password: password})
	if !errors.Is(err, accounts.ErrLimited) || c.get("/me").Status != 200 {
		t.Fatal("failed submission must keep access")
	}
	link := request()
	check(c.get("/me"), 200)
	check(e.rpc(key.Token, "tools/list", nil), 200)
	check(device.post(preview, link), 200)
	check(device.post(preview, link), 200)
	check(c.delete(deletion), 204)
	check(device.post(confirm, link), 400)
	expired := request()
	e.clock.Advance(31 * time.Minute)
	check(device.post(preview, expired), 400)
	link = request()
	check(device.post(confirm, link), 202)
	check(device.post(confirm, link), 400)
	check(c.get("/me"), 401)
	check(e.rpc(key.Token, "tools/list", nil), 401)
	store.DeleteErr = errors.New("store offline")
	if err := service.RunPendingDeletions(t.Context()); err == nil || len(inbox) != 0 || len(store.Keys()) <= len(files) {
		t.Fatal("failed cleanup must retain pictures and defer the receipt")
	}
	store.DeleteErr = nil
	for range 2 {
		if err := service.RunPendingDeletions(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	msg := inbox.next(t, accounts.DeletionCompleted)
	if msg.Token != "" || msg.Recipient != "first@example.org" || len(inbox) != 0 {
		t.Fatal("unexpected completion message")
	}
	if !reflect.DeepEqual(files, store.Keys()) || !reflect.DeepEqual(rows, e.rows()) {
		t.Fatal("unexpected data left after cleanup")
	}
	check(device.get("/shared/"+first.token), 404)
	check(device.get("/shared/"+other.token), 200)
	check(other.owner.get("/me"), 200)
	check(other.owner.get("/wishes/"+other.wish.Id.String()+"/picture"), 200)
	check(e.rpc(otherKey.Token, "tools/list", nil), 200)
}

func TestSharedDeletionUnverified(t *testing.T) {
	t.Parallel()
	e := buildMailEnv(t, false, nil, nil, make(capturedMail, 4), func(c *config.Config) { c.SMTP.Host = "smtp.example.org" })
	c := e.client()
	c.signup(totpEmail)
	res := c.post("/v1/accounts/current/deletion", map[string]string{"current_password": password})
	if res.Status != 202 || !bytes.Contains(res.Body, []byte("accepted")) || c.get("/me").Status != 401 {
		t.Fatal("expected immediate deletion")
	}
}

const (
	profilePath = "/v1/accounts/current/profile"
	avatarPath  = profilePath + "/picture"
)

func profilePicture(t *testing.T, c *client) string {
	t.Helper()
	res := c.putRaw(avatarPath, "image/png", picturetest.PNG(2, 2))
	if res.Status != 200 {
		t.Fatalf("picture upload: %d", res.Status)
	}
	var p struct {
		ID      string `json:"account_id"`
		Version string `json:"picture_version"`
	}
	res.decode(t, &p)
	return "/v1/accounts/" + p.ID + "/pictures/" + p.Version
}

func TestPrivateProfile(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	user, other := e.client(), e.client()
	user.signup(totpEmail)
	other.signup("other@example.com")
	checkName := func(res response, want *string) {
		t.Helper()
		var p struct {
			Name  *string `json:"display_name"`
			Email string  `json:"email"`
		}
		res.decode(t, &p)
		if res.Status != 200 || p.Email != totpEmail || !reflect.DeepEqual(p.Name, want) {
			t.Fatalf("profile: %d %s", res.Status, res.Body)
		}
	}
	checkName(user.get(profilePath), nil)
	name := "Ada Lovelace"
	checkName(user.put(profilePath, map[string]string{"display_name": "  " + name + " "}), &name)
	for _, input := range []map[string]string{{"display_name": " "}, {"display_name": "a\nb"}, {"email": "other@example.com"}} {
		profileRefusal(t, user.put(profilePath, input), 400, "invalid")
	}
	checkName(user.get(profilePath), &name)
	checkName(user.put(profilePath, map[string]any{"display_name": nil}), nil)
	path := profilePicture(t, user)
	res := user.get(path)
	tag := res.Header.Get("ETag")
	if res.Status != 200 || res.Header.Get("Content-Type") != "image/jpeg" || res.Header.Get("Cache-Control") != "private, no-cache" || tag == "" {
		t.Fatalf("picture: %d", res.Status)
	}
	cached := http.Header{"If-None-Match": {tag}}
	profileRefusal(t, other.getWith(path, cached), 404, "missing")
	profileRefusal(t, e.client().getWith(path, cached), 401, "unauthorized")
	profileRefusal(t, user.putRaw(avatarPath, "image/jpeg", []byte("broken")), 400, "invalid")
	profileRefusal(t, user.putRaw(avatarPath, "image/jpeg", make([]byte, 5<<20+1)), 413, "large")
	if got := user.getWith(path, cached); got.Status != 304 || len(got.Body) != 0 {
		t.Fatal("failed upload changed cached picture")
	}
	large := picturetest.PNGWith(picturetest.PNG(2, 2), picturetest.PNGChunk("paDd", make([]byte, 2<<20)))
	if got := user.putRaw(avatarPath, "image/png", large); got.Status != 200 {
		t.Fatalf("large profile picture: %d %s", got.Status, got.Body)
	}
	next := profilePicture(t, user)
	profileRefusal(t, user.getWith(path, cached), 404, "missing")
	if got := user.delete(avatarPath); got.Status != 200 {
		t.Fatalf("remove: %d", got.Status)
	}
	profileRefusal(t, user.get(next), 404, "missing")
}

func TestOwnerSessionsLogoutAll(t *testing.T) {
	t.Parallel()
	f := newShared(t)
	e := f.env
	a, b, other := f.owner, e.client(), e.client()
	const list = "/v1/sessions"
	expired := a.copy()
	e.clock.Advance(2 * time.Hour)
	revoked := e.client()
	if revoked.post(list, loginBody()).Status != 200 || revoked.delete(list+"/current").Status != 204 || a.post(list, loginBody()).Status != 200 || expired.get("/me").Status != 401 {
		t.Fatal("inactive session setup")
	}
	guest := e.client()
	guest.put(f.path(f.single), map[string]any{})
	other.signup("other@example.com")
	key := a.createToken("reader", "read")
	full := a.createToken("cli", "full")
	const logout = list + "/logout-all"
	if b.get(list).Status != 401 || b.post(logout, nil).Status != 401 {
		t.Fatal("missing session accepted")
	}
	if b.post(list, loginBody()).Status != 200 {
		t.Fatal("second login")
	}
	if guest.get(list).Status != 401 || guest.post(logout, nil).Status != 401 {
		t.Fatal("non-owner credential accepted")
	}
	bearer := func(secret string) http.Header { return http.Header{"Authorization": {"Bearer " + secret}} }
	for _, secret := range []string{key.Token, full.Token} {
		client := e.client()
		wantCode(t, client.getWith(list, bearer(secret)), 401, "unauthorized")
		wantCode(t, client.send("POST", logout, nil, "", bearer(secret)), 401, "unauthorized")
	}
	e.clock.Advance(10 * time.Minute)
	if a.get("/me").Status != 200 {
		t.Fatal("session no longer active")
	}
	saved := a.copy()
	page := func(cursor string) (bool, string) {
		t.Helper()
		res := a.get(list + "?limit=1" + cursor)
		var v accounts.SessionPage
		res.decode(t, &v)
		if res.Status != 200 || len(v.Items) != 1 {
			t.Fatal("expected one session")
		}
		if !v.Items[0].CreatedAt.Equal(v.Items[0].LastUsedAt) || !v.Items[0].CreatedAt.Before(e.clock.Now()) {
			t.Fatal("expected sign-in time without activity tracking")
		}
		return v.Items[0].Current, v.NextCursor
	}
	if find(t, f.view(t, guest), f.single).Mine == nil {
		t.Fatal("missing guest reservation")
	}
	first, next := page("")
	if next == "" {
		t.Fatal("missing cursor")
	}
	second, end := page("&cursor=" + next)
	if first == second || end != "" {
		t.Fatal("wrong current marker or owner scope")
	}
	a.noCSRF = true
	if a.post(logout, nil).Status != 403 {
		t.Fatal("missing proof accepted")
	}
	a.noCSRF = false
	a.origin = "https://elsewhere.example"
	if a.post(logout, nil).Status != 403 {
		t.Fatal("foreign origin accepted")
	}
	a.origin = origin
	if a.get("/me").Status != 200 || b.get("/me").Status != 200 {
		t.Fatal("refusal ended a live session")
	}
	if a.post(logout, nil).Status != 204 || len(a.cookies) != 0 {
		t.Fatal("cookies not expired")
	}
	if saved.get("/me").Status != 401 || b.get("/me").Status != 401 || other.get("/me").Status != 200 || e.rpc(key.Token, "tools/list", nil).Status != 200 {
		t.Fatal("wrong logout scope")
	}
	if e.client().getWith("/me", bearer(key.Token)).Status != 401 || e.client().getWith("/me", bearer(full.Token)).Status != 200 {
		t.Fatal("key scopes changed")
	}
	if find(t, f.view(t, guest), f.single).Mine == nil {
		t.Fatal("guest session lost")
	}
}
