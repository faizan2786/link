package link

import (
	"testing"
)

func TestKeyValid(t *testing.T) {
	t.Parallel()

	key := Key("myKey1")
	if err := key.Validate(); err != nil {
		t.Errorf("validate() = got error: %s; want: nil", err)
	}

	key = Key("my-short-key")
	if err := key.Validate(); err != nil {
		t.Errorf("validate() = got error: %s; want: nil", err)
	}
}

func TestKeyInvalid(t *testing.T) {
	t.Parallel()

	//  an empty key
	var key Key
	if err := key.Validate(); err == nil {
		t.Error("validate() = got nil; want: error")
	}

	// a short key
	key = Key("myKey")
	if err := key.Validate(); err == nil {
		t.Error("validate() = got nil; want: error")
	}

	// a long key
	key = Key("my-short-key-123")
	if err := key.Validate(); err == nil {
		t.Error("validate() = got nil; want: error")
	}
}

func TestLinkValid(t *testing.T) {
	t.Parallel()

	// validate without key
	link := Link{RawURL: "https://www.mylink.com"}
	if err := link.Validate(""); err != nil {
		t.Errorf("validate() = got error: %s; want: nil", err)
	}

	// with a key
	link.Key = "my-short-link"
	if err := link.Validate(""); err != nil {
		t.Errorf("validate() = got error: %s; want: nil", err)
	}
}

func TestLinkInvalid(t *testing.T) {
	t.Parallel()

	// link without scheme
	link := Link{RawURL: "www.mylink.com"}
	if err := link.Validate(""); err == nil {
		t.Error("validate() = got nil; want: error")
	}

	// link with invalid scheme
	link = Link{RawURL: "ftp://www.mylink.com"}
	if err := link.Validate(""); err == nil {
		t.Error("validate() = got nil; want: error")
	}

	// link pointing to self domain
	link = Link{RawURL: "http://www.myservice.com/resolve"}
	if err := link.Validate("www.myservice.com"); err == nil {
		t.Error("validate() = got nil; want: error")
	}
}

func TestGetKey(t *testing.T) {
	t.Parallel()

	// link without key
	link := Link{RawURL: "https://www.mylink.com"}
	want := Key("aNLkfRSg")

	got, err := getKey(link)
	if err != nil {
		t.Fatalf("got error: %s; want: nil", err)
	}

	// check length of the generated key (must be 8 characters)
	if len(got) != 8 {
		t.Fatalf("got key length: %d; want: %d", len(got), 8)
	}

	if got != want {
		t.Fatalf("got: %q; want: %q", got, want)
	}

	// link with a key
	link = Link{RawURL: "https://www.mylink.com", Key: "my-short-link"}
	want = "my-short-link"

	got, err = getKey(link)
	if err != nil {
		t.Fatalf("got error: %s; want: nil", err)
	}
	if got != want {
		t.Fatalf("got: %q; want: %q", got, want)
	}
}
