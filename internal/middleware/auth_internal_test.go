package middleware

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	clerk "github.com/clerk/clerk-sdk-go/v2"
)

func TestJWKCache(t *testing.T) {
	t.Run("caches a key so repeated lookups don't re-fetch", func(t *testing.T) {
		var calls int32
		fetch := func(_ context.Context, kid string) (*clerk.JSONWebKey, error) {
			atomic.AddInt32(&calls, 1)
			return &clerk.JSONWebKey{KeyID: kid}, nil
		}
		c := newJWKCache(time.Hour, fetch)

		k1, err := c.get(context.Background(), "kid-1")
		if err != nil {
			t.Fatalf("first get: %v", err)
		}
		k2, err := c.get(context.Background(), "kid-1")
		if err != nil {
			t.Fatalf("second get: %v", err)
		}
		if got := atomic.LoadInt32(&calls); got != 1 {
			t.Errorf("expected 1 fetch for a cached key, got %d", got)
		}
		if k1 != k2 {
			t.Errorf("expected the same cached key instance on both lookups")
		}
	})

	t.Run("fetches once per distinct key ID", func(t *testing.T) {
		var calls int32
		fetch := func(_ context.Context, kid string) (*clerk.JSONWebKey, error) {
			atomic.AddInt32(&calls, 1)
			return &clerk.JSONWebKey{KeyID: kid}, nil
		}
		c := newJWKCache(time.Hour, fetch)

		if _, err := c.get(context.Background(), "kid-1"); err != nil {
			t.Fatalf("get kid-1: %v", err)
		}
		if _, err := c.get(context.Background(), "kid-2"); err != nil {
			t.Fatalf("get kid-2: %v", err)
		}
		if got := atomic.LoadInt32(&calls); got != 2 {
			t.Errorf("expected 2 fetches for 2 distinct key IDs, got %d", got)
		}
	})

	t.Run("re-fetches once the cached entry has expired", func(t *testing.T) {
		var calls int32
		fetch := func(_ context.Context, kid string) (*clerk.JSONWebKey, error) {
			atomic.AddInt32(&calls, 1)
			return &clerk.JSONWebKey{KeyID: kid}, nil
		}
		// Negative TTL: entries are born already expired, so every lookup misses.
		c := newJWKCache(-time.Second, fetch)

		if _, err := c.get(context.Background(), "kid-1"); err != nil {
			t.Fatalf("first get: %v", err)
		}
		if _, err := c.get(context.Background(), "kid-1"); err != nil {
			t.Fatalf("second get: %v", err)
		}
		if got := atomic.LoadInt32(&calls); got != 2 {
			t.Errorf("expected 2 fetches when entries expire immediately, got %d", got)
		}
	})

	t.Run("prunes expired entries when writing a new one", func(t *testing.T) {
		fetch := func(_ context.Context, kid string) (*clerk.JSONWebKey, error) {
			return &clerk.JSONWebKey{KeyID: kid}, nil
		}
		c := newJWKCache(time.Hour, fetch)

		// Seed an entry, then force it expired to stand in for a rotated-out key.
		if _, err := c.get(context.Background(), "kid-old"); err != nil {
			t.Fatalf("seed kid-old: %v", err)
		}
		c.mu.Lock()
		e := c.entries["kid-old"]
		e.expiresAt = time.Now().Add(-time.Hour)
		c.entries["kid-old"] = e
		c.mu.Unlock()

		// Fetching a different key triggers a write, which should sweep kid-old.
		if _, err := c.get(context.Background(), "kid-new"); err != nil {
			t.Fatalf("get kid-new: %v", err)
		}

		c.mu.RLock()
		_, hasOld := c.entries["kid-old"]
		_, hasNew := c.entries["kid-new"]
		n := len(c.entries)
		c.mu.RUnlock()

		if hasOld {
			t.Errorf("expected the expired kid-old entry to be pruned")
		}
		if !hasNew {
			t.Errorf("expected kid-new to be cached")
		}
		if n != 1 {
			t.Errorf("expected exactly 1 live entry after prune, got %d", n)
		}
	})

	t.Run("propagates fetch errors and caches nothing", func(t *testing.T) {
		wantErr := errors.New("clerk unreachable")
		var calls int32
		fetch := func(_ context.Context, _ string) (*clerk.JSONWebKey, error) {
			atomic.AddInt32(&calls, 1)
			return nil, wantErr
		}
		c := newJWKCache(time.Hour, fetch)

		if _, err := c.get(context.Background(), "kid-1"); !errors.Is(err, wantErr) {
			t.Fatalf("expected the fetch error to propagate, got %v", err)
		}
		// A failed fetch must not be cached — the next lookup retries.
		if _, err := c.get(context.Background(), "kid-1"); !errors.Is(err, wantErr) {
			t.Fatalf("expected retry to surface the error, got %v", err)
		}
		if got := atomic.LoadInt32(&calls); got != 2 {
			t.Errorf("expected 2 fetches (no negative caching), got %d", got)
		}
	})

	t.Run("is safe under concurrent access", func(t *testing.T) {
		fetch := func(_ context.Context, kid string) (*clerk.JSONWebKey, error) {
			return &clerk.JSONWebKey{KeyID: kid}, nil
		}
		c := newJWKCache(time.Hour, fetch)

		var wg sync.WaitGroup
		for i := 0; i < 50; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if _, err := c.get(context.Background(), "kid-1"); err != nil {
					t.Errorf("concurrent get: %v", err)
				}
			}()
		}
		wg.Wait()
	})
}

func TestExtractClerkProfile(t *testing.T) {
	strPtr := func(s string) *string { return &s }

	tests := []struct {
		name      string
		user      *clerk.User
		wantEmail string
		wantName  string
	}{
		{
			name:      "nil user",
			user:      nil,
			wantEmail: "",
			wantName:  "",
		},
		{
			name: "primary email selected among several, full name",
			user: &clerk.User{
				PrimaryEmailAddressID: strPtr("id-b"),
				EmailAddresses: []*clerk.EmailAddress{
					{ID: "id-a", EmailAddress: "a@example.com"},
					{ID: "id-b", EmailAddress: "b@example.com"},
				},
				FirstName: strPtr("Ada"),
				LastName:  strPtr("Lovelace"),
			},
			wantEmail: "b@example.com",
			wantName:  "Ada Lovelace",
		},
		{
			name: "no primary email id yields empty email",
			user: &clerk.User{
				EmailAddresses: []*clerk.EmailAddress{{ID: "id-a", EmailAddress: "a@example.com"}},
				FirstName:      strPtr("Ada"),
			},
			wantEmail: "",
			wantName:  "Ada",
		},
		{
			name: "primary id points to a missing address yields empty email",
			user: &clerk.User{
				PrimaryEmailAddressID: strPtr("id-missing"),
				EmailAddresses:        []*clerk.EmailAddress{{ID: "id-a", EmailAddress: "a@example.com"}},
			},
			wantEmail: "",
			wantName:  "",
		},
		{
			name:      "only last name",
			user:      &clerk.User{LastName: strPtr("Turing")},
			wantEmail: "",
			wantName:  "Turing",
		},
		{
			name:      "nil name pointers",
			user:      &clerk.User{},
			wantEmail: "",
			wantName:  "",
		},
		{
			name:      "empty-string name parts are ignored",
			user:      &clerk.User{FirstName: strPtr(""), LastName: strPtr("")},
			wantEmail: "",
			wantName:  "",
		},
		{
			name: "nil email entry in the list is skipped",
			user: &clerk.User{
				PrimaryEmailAddressID: strPtr("id-b"),
				EmailAddresses:        []*clerk.EmailAddress{nil, {ID: "id-b", EmailAddress: "b@example.com"}},
			},
			wantEmail: "b@example.com",
			wantName:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			email, name := extractClerkProfile(tt.user)
			if email != tt.wantEmail {
				t.Errorf("email: got %q, want %q", email, tt.wantEmail)
			}
			if name != tt.wantName {
				t.Errorf("name: got %q, want %q", name, tt.wantName)
			}
		})
	}
}

func TestFindKeyByID(t *testing.T) {
	t.Run("set containing the requested kid returns that key", func(t *testing.T) {
		set := &clerk.JSONWebKeySet{
			Keys: []*clerk.JSONWebKey{
				{KeyID: "kid-a"},
				{KeyID: "kid-b"},
			},
		}
		key, err := findKeyByID(set, "kid-b")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if key.KeyID != "kid-b" {
			t.Errorf("expected key id kid-b, got %s", key.KeyID)
		}
	})

	t.Run("non-empty set without the kid returns errUnknownKeyID", func(t *testing.T) {
		set := &clerk.JSONWebKeySet{
			Keys: []*clerk.JSONWebKey{{KeyID: "kid-a"}},
		}
		_, err := findKeyByID(set, "kid-missing")
		if !errors.Is(err, errUnknownKeyID) {
			t.Errorf("expected errUnknownKeyID, got %v", err)
		}
	})

	t.Run("set with Keys empty returns errEmptyKeySet", func(t *testing.T) {
		set := &clerk.JSONWebKeySet{Keys: []*clerk.JSONWebKey{}}
		_, err := findKeyByID(set, "kid-a")
		if !errors.Is(err, errEmptyKeySet) {
			t.Errorf("expected errEmptyKeySet, got %v", err)
		}
	})

	t.Run("nil set returns errEmptyKeySet", func(t *testing.T) {
		_, err := findKeyByID(nil, "kid-a")
		if !errors.Is(err, errEmptyKeySet) {
			t.Errorf("expected errEmptyKeySet, got %v", err)
		}
	})
}

func TestJWKFetchErrorStatus(t *testing.T) {
	t.Run("errUnknownKeyID returns 401", func(t *testing.T) {
		if got := jwkFetchErrorStatus(errUnknownKeyID); got != 401 {
			t.Errorf("expected 401, got %d", got)
		}
	})

	t.Run("wrapped errUnknownKeyID returns 401", func(t *testing.T) {
		wrapped := fmt.Errorf("fetch jwks: %w", errUnknownKeyID)
		if got := jwkFetchErrorStatus(wrapped); got != 401 {
			t.Errorf("expected 401, got %d", got)
		}
	})

	t.Run("errEmptyKeySet returns 503", func(t *testing.T) {
		if got := jwkFetchErrorStatus(errEmptyKeySet); got != 503 {
			t.Errorf("expected 503, got %d", got)
		}
	})

	t.Run("plain transport error returns 503", func(t *testing.T) {
		if got := jwkFetchErrorStatus(errors.New("dial tcp: connection refused")); got != 503 {
			t.Errorf("expected 503, got %d", got)
		}
	})

	t.Run("clerk API error with 401 returns 503", func(t *testing.T) {
		apiErr := &clerk.APIErrorResponse{HTTPStatusCode: 401}
		if got := jwkFetchErrorStatus(apiErr); got != 503 {
			t.Errorf("expected 503, got %d", got)
		}
	})

	t.Run("clerk API error with 429 returns 503", func(t *testing.T) {
		apiErr := &clerk.APIErrorResponse{HTTPStatusCode: 429}
		if got := jwkFetchErrorStatus(apiErr); got != 503 {
			t.Errorf("expected 503, got %d", got)
		}
	})

	t.Run("clerk API error with 500 returns 503", func(t *testing.T) {
		apiErr := &clerk.APIErrorResponse{HTTPStatusCode: 500}
		if got := jwkFetchErrorStatus(apiErr); got != 503 {
			t.Errorf("expected 503, got %d", got)
		}
	})
}
