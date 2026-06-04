package link

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// a URL shortener service to shorten and resolve [Link]
// (safe to use concurrently).
type Shortener struct {
	serviceURL string        // hostname name of the link server
	muLinks    sync.RWMutex  // a read-write mutex for concurrent reads
	links      map[Key]*Link // an in-memory DB (i.e. a hashmap) to store and retrieve Link with its Key
	// we need to store the link's pointer so that we can increment its Clicks `atomically` using its address
	// (we can't store Links by value because in Go, the map values are unaddressable!)
}

// returns a new shortener service instance
func NewShortener(serviceURL string) *Shortener {
	sh := &Shortener{}
	sh.serviceURL = serviceURL
	sh.links = map[Key]*Link{}
	return sh
}

// creates a [Key] for given [Link] and store it in the in-memory DB
func (sh *Shortener) Shorten(link Link) (Key, error) {

	if err := link.Validate(sh.serviceURL); err != nil {
		return "", fmt.Errorf("validating link: %w: %w", err, ErrBadRequest)
	}

	key, err := getKey(link)
	if err != nil {
		return "", err
	} else {
		link.Key = key // set the key in link
	}

	// lock the DB for read and write
	sh.muLinks.Lock()
	defer sh.muLinks.Unlock()

	// check if key already exists in the DB
	// (Note: reading from a nil map is safe and returns element type's zero value)
	if _, ok := sh.links[key]; ok {
		return "", fmt.Errorf("saving: key %q already has an associated link: %w", key, ErrConflict)
	}

	// initialise the map (if not done already) before using
	if sh.links == nil {
		sh.links = map[Key]*Link{}
	}

	sh.links[key] = &link // persist the key

	return key, nil
}

// Resolves given [Key] to its [Link].
func (sh *Shortener) Resolve(key Key) (Link, error) {

	if err := key.Validate(); err != nil {
		return Link{}, fmt.Errorf("validating key: %w: %w", err, ErrBadRequest)
	}

	// Lock the DB for read access
	sh.muLinks.RLock()
	defer sh.muLinks.RUnlock()

	link, ok := sh.links[key]
	if !ok {
		return Link{}, fmt.Errorf("retrieving: no link associated with the key %q: %w", key, ErrNotFound)
	}

	// increment the Clicks value atomically (to avoid race)
	newClicks := atomic.AddUint64(&link.Clicks, 1)

	// return a manual copy with the updated click count
	// (as opposed to using `return *link` which read the clicks and cause race!)
	linkCopy := Link{
		RawURL: link.RawURL,
		Key:    key,
		Clicks: newClicks,
	}

	return linkCopy, nil
}

// Update the destination URL of an existing key
func (sh *Shortener) Update(key Key, dst Link) error {

	// validate the link
	if err := dst.Validate(sh.serviceURL); err != nil {
		return fmt.Errorf("validating link: %w: %w", err, ErrBadRequest)
	}

	sh.muLinks.Lock()
	defer sh.muLinks.Unlock()

	if _, ok := sh.links[key]; !ok {
		return fmt.Errorf("retrieving: no link associated with the key %q: %w", key, ErrNotFound)
	}

	// if found, update only the destination URL to preserve clicks and key
	sh.links[key].RawURL = dst.RawURL

	return nil
}
