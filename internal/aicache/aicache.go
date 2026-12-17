// Package aicache keeps the texts written by the model in the database, so
// that a page rarely waits for it: the local model needs about a minute
// per synthesis.
//
// An entry remembers which articles it was written from. While they are
// the same, it is served as is. Once they change, the old text is still
// served at once and a new one is written in the background, for the next
// visit. Only a text never written before, or too old, makes the caller
// wait.
package aicache

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"

	"goquickactu/db"
	"goquickactu/models"
)

// retention is how long an entry nobody regenerates is kept.
const retention = 30 * 24 * time.Hour

// Policy tells when an entry whose articles changed is written again.
type Policy struct {
	// RefreshAfter is the minimum age of an entry before it is rewritten.
	RefreshAfter time.Duration
	// MaxStale is the age from which an outdated entry is no longer
	// served: the caller waits for the new one.
	MaxStale time.Duration
}

type entry struct {
	fingerprint string
	content     []byte
	generatedAt time.Time
}

type store interface {
	load(key string) (entry, error) // sql.ErrNoRows when absent
	save(key string, e entry) error
}

type cache struct {
	store store
	// flight merges the concurrent generations of one key.
	flight singleflight.Group
	// background lets one refresh run at a time: the model handles one
	// request at a time, and visitors must not queue behind refreshes.
	background sync.Mutex
	// refreshing holds the keys with a refresh waiting or running.
	refreshing sync.Map
}

var shared = &cache{store: dbStore{}}

// Fingerprint identifies a set of articles, whatever their order.
func Fingerprint(articles []models.Article) string {
	links := make([]string, len(articles))
	for i, a := range articles {
		links[i] = a.Link
	}
	sort.Strings(links)
	sum := sha256.Sum256([]byte(strings.Join(links, "\n")))
	return hex.EncodeToString(sum[:])
}

// Get returns the entry of key, calling generate only when needed (see the
// package comment). fingerprint is that of the articles generate uses.
func Get[T any](key, fingerprint string, p Policy, generate func() (T, error)) (T, error) {
	return get(shared, key, fingerprint, p, generate)
}

// Warm writes the entry of key if it is missing or outdated, and waits for
// it. It takes its turn among the background refreshes.
func Warm[T any](key, fingerprint string, generate func() (T, error)) error {
	return warm(shared, key, fingerprint, generate)
}

func get[T any](c *cache, key, fingerprint string, p Policy, generate func() (T, error)) (T, error) {
	if e, v, ok := read[T](c, key); ok {
		age := time.Since(e.generatedAt)
		if e.fingerprint == fingerprint || age < p.RefreshAfter {
			return v, nil
		}
		if age < p.MaxStale {
			refresh(c, key, fingerprint, generate)
			return v, nil
		}
	}
	return write(c, key, fingerprint, generate)
}

func warm[T any](c *cache, key, fingerprint string, generate func() (T, error)) error {
	c.background.Lock()
	defer c.background.Unlock()
	if e, _, ok := read[T](c, key); ok && e.fingerprint == fingerprint {
		return nil
	}
	_, err := write(c, key, fingerprint, generate)
	return err
}

func refresh[T any](c *cache, key, fingerprint string, generate func() (T, error)) {
	if _, busy := c.refreshing.LoadOrStore(key, true); busy {
		return
	}
	go func() {
		defer c.refreshing.Delete(key)
		if err := warm(c, key, fingerprint, generate); err != nil {
			log.Printf("aicache: refresh of %q failed: %v", key, err)
		}
	}()
}

// read returns a stored entry. A cache that cannot be read is only a slow
// answer, so errors are logged and count as an absent entry.
func read[T any](c *cache, key string) (entry, T, bool) {
	var v T
	e, err := c.store.load(key)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			log.Printf("aicache: reading %q: %v", key, err)
		}
		return entry{}, v, false
	}
	if err := json.Unmarshal(e.content, &v); err != nil {
		log.Printf("aicache: decoding %q: %v", key, err)
		return entry{}, v, false
	}
	return e, v, true
}

func write[T any](c *cache, key, fingerprint string, generate func() (T, error)) (T, error) {
	v, err, _ := c.flight.Do(key, func() (any, error) {
		start := time.Now()
		v, err := generate()
		if err != nil {
			return nil, err
		}
		log.Printf("aicache: %q written in %s", key, time.Since(start).Round(time.Second))

		content, err := json.Marshal(v)
		if err == nil {
			err = c.store.save(key, entry{fingerprint, content, time.Now()})
		}
		if err != nil {
			log.Printf("aicache: saving %q: %v", key, err)
		}
		return v, nil
	})
	if err != nil {
		var zero T
		return zero, err
	}
	return v.(T), nil
}

type dbStore struct{}

func (dbStore) load(key string) (entry, error) {
	conn, err := db.Connect()
	if err != nil {
		return entry{}, err
	}
	var e entry
	err = conn.QueryRowContext(context.Background(),
		`SELECT fingerprint, content, generated_at FROM ai_cache WHERE key = $1`, key).
		Scan(&e.fingerprint, &e.content, &e.generatedAt)
	return e, err
}

func (dbStore) save(key string, e entry) error {
	conn, err := db.Connect()
	if err != nil {
		return err
	}
	if _, err := conn.ExecContext(context.Background(), `
		INSERT INTO ai_cache (key, fingerprint, content, generated_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (key) DO UPDATE SET
			fingerprint = EXCLUDED.fingerprint,
			content = EXCLUDED.content,
			generated_at = EXCLUDED.generated_at
	`, key, e.fingerprint, e.content, e.generatedAt); err != nil {
		return err
	}
	_, err = conn.ExecContext(context.Background(),
		`DELETE FROM ai_cache WHERE generated_at < $1`, time.Now().Add(-retention))
	return err
}
