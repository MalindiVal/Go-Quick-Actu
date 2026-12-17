package aicache

import (
	"database/sql"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"goquickactu/models"
)

type memStore struct {
	mu sync.Mutex
	m  map[string]entry
}

func (s *memStore) load(key string) (entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.m[key]
	if !ok {
		return entry{}, sql.ErrNoRows
	}
	return e, nil
}

func (s *memStore) save(key string, e entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key] = e
	return nil
}

var policy = Policy{RefreshAfter: 10 * time.Minute, MaxStale: 24 * time.Hour}

func newCache(fingerprint string, age time.Duration) (*cache, *memStore) {
	s := &memStore{m: map[string]entry{}}
	if fingerprint != "" {
		s.m["k"] = entry{fingerprint, []byte(`"old"`), time.Now().Add(-age)}
	}
	return &cache{store: s}, s
}

func TestGetServesStoredEntry(t *testing.T) {
	for name, tc := range map[string]struct {
		fingerprint string
		age         time.Duration
	}{
		"same articles, even old": {"a", 72 * time.Hour},
		"new articles, recent":    {"b", time.Minute},
	} {
		t.Run(name, func(t *testing.T) {
			c, _ := newCache(tc.fingerprint, tc.age)
			got, err := get(c, "k", "a", policy, func() (string, error) {
				t.Error("generate must not be called")
				return "", nil
			})
			if err != nil || got != "old" {
				t.Fatalf("got %q, %v", got, err)
			}
		})
	}
}

func TestGetServesStaleThenRefreshes(t *testing.T) {
	c, s := newCache("a", time.Hour)
	release := make(chan struct{})
	generate := func() (string, error) { <-release; return "new", nil }

	// generate is blocked: an answer proves that nobody waits for it.
	if got, err := get(c, "k", "b", policy, generate); err != nil || got != "old" {
		t.Fatalf("got %q, %v", got, err)
	}
	close(release)

	deadline := time.Now().Add(5 * time.Second)
	for {
		if e, _ := s.load("k"); string(e.content) == `"new"` && e.fingerprint == "b" {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the entry was not refreshed")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestGetWaitsWhenTooOldOrMissing(t *testing.T) {
	for name, stored := range map[string]string{"too old": "a", "missing": ""} {
		t.Run(name, func(t *testing.T) {
			c, _ := newCache(stored, 48*time.Hour)
			got, err := get(c, "k", "b", policy, func() (string, error) { return "new", nil })
			if err != nil || got != "new" {
				t.Fatalf("got %q, %v", got, err)
			}
		})
	}
}

func TestGetMergesConcurrentGenerations(t *testing.T) {
	c, _ := newCache("", 0)
	var calls atomic.Int32
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() {
			_, _ = get(c, "k", "a", policy, func() (string, error) {
				calls.Add(1)
				time.Sleep(50 * time.Millisecond)
				return "new", nil
			})
		})
	}
	wg.Wait()
	if n := calls.Load(); n != 1 {
		t.Fatalf("generate called %d times", n)
	}
}

func TestGetDoesNotStoreErrors(t *testing.T) {
	c, s := newCache("", 0)
	if _, err := get(c, "k", "a", policy, func() (string, error) { return "", errors.New("down") }); err == nil {
		t.Fatal("expected an error")
	}
	if len(s.m) != 0 {
		t.Fatal("a failure must not be stored")
	}
}

func TestFingerprintIgnoresOrder(t *testing.T) {
	a, b := models.Article{Link: "a"}, models.Article{Link: "b"}
	if Fingerprint([]models.Article{a, b}) != Fingerprint([]models.Article{b, a}) {
		t.Error("order must not matter")
	}
	if Fingerprint([]models.Article{a}) == Fingerprint([]models.Article{a, b}) {
		t.Error("different articles must differ")
	}
}
