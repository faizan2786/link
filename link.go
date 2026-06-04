package link

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
)

// define custom errors

var (
	ErrConflict   = errors.New("resource conflict")
	ErrNotFound   = errors.New("resource not found")
	ErrInternal   = errors.New("internal server error")
	ErrBadRequest = errors.New("invalid request")
)

// a short key associated with a [Link].
type Key string

// a URL string with its [Key].
type Link struct {
	// RawURL is the original URL of the link.
	RawURL string `json:"url"`
	// Key is the shortened key of the URL.
	Key Key
	// Clicks is the number of times the link has been visited
	Clicks uint64
}

func (k Key) Empty() bool {
	return k == ""
}

func (k Key) Validate() error {
	const minLen = 6
	const maxLen = 15

	if len(k) < minLen {
		return fmt.Errorf("key %q too short: length must be at least %d characters", k, minLen)
	}

	if len(k) > maxLen {
		return fmt.Errorf("key %q too long: length must be at most %d characters", k, maxLen)
	}

	return nil
}

func (l Link) Validate(serviceURL string) error {

	// parse the URL string
	u, err := url.ParseRequestURI(l.RawURL)
	if err != nil {
		return err
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("scheme must be http or https")
	}

	if u.Host == "" {
		return errors.New("host can not be empty")
	}

	// check if the given link points back to our service and block (to avoid indefinite redirects!)
	if u.Host == serviceURL {
		return fmt.Errorf("given URL must not point to this service: %q", serviceURL)
	}

	// also validate the associated (key if it exists)
	if !l.Key.Empty() {
		if err := l.Key.Validate(); err != nil {
			return err
		}
	}

	return nil
}

// creates an 8 character long [Key] if it doesn't exist for the given [Link]
// otherwise, returns the provided key.
func getKey(link Link) (Key, error) {
	key := link.Key

	// generate a key if it doesn't exist
	if key.Empty() {
		// hash the link using SHA-256 algorithm
		hash := sha256.Sum256([]byte(link.RawURL))

		// encode hash's first 6 bytes (48 bits) using base64 encoding
		// (to get an 8 characters long base64 string)
		keyStr := base64.RawURLEncoding.EncodeToString(hash[:6])

		key = Key(keyStr)
	}

	return key, nil
}
