package link

import (
	"testing"
)

func TestShorten(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		link Link
		key  Key
	}{
		{
			name: "valid-1",
			link: Link{RawURL: "https://www.mytestlink.com"},
		},
		{
			name: "valid-2",
			link: Link{RawURL: "https://www.mytestlink2.com"},
		},
	}

	var service Shortener

	// use parallel sub-tests
	// (so that we can detect if there's any race condition with -race flag)
	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			want, _ := getKey(tt.link)
			got, err := service.Shorten(tt.link)
			if err != nil {
				t.Fatalf("got error: %s; want: nil", err)
			}

			if got != want {
				t.Fatalf("got key = %s; want = %s", got, want)
			}
		})
	}
}

func TestResolve(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		key  Key
		want Link
	}{
		{
			name: "case1",
			key:  "my-key-1",
			want: Link{RawURL: "http://www.myTestLink.com", Key: "my-key-1", Clicks: 1},
		},
		{
			name: "case2",
			key:  "my-key-2",
			want: Link{RawURL: "http://www.myTestLink2.com", Key: "my-key-2", Clicks: 2},
		},
	}

	testData := map[Key]*Link{}

	// populate test data with expected keys and few extra
	testData["my-key-1"] = &Link{RawURL: "http://www.myTestLink.com"}
	testData["my-key-2"] = &Link{RawURL: "http://www.myTestLink2.com"}
	testData["test-key-1"] = &Link{RawURL: "http://www.myLink.com"}
	testData["test-key-2"] = &Link{RawURL: "http://www.myLink2.com"}

	var service Shortener
	service.links = testData // bind the test data to the service's in-memory db

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := service.Resolve(tt.key)
			if err != nil {
				t.Fatalf("got error: %s; want: nil", err)
			}

			// test multiple clicks for test case 2
			if tt.name == "case2" {
				got, _ = service.Resolve(tt.key)
			}

			if got != tt.want {
				t.Fatalf("got link = %+v; want = %+v", got, tt.want)
			}
		})
	}
}

// test shorten operation followed by resolve
func TestShortenAndResolve(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		link Link
		want Link
	}{
		{
			name: "valid-1",
			link: Link{RawURL: "https://www.mytestlink.com"},
			want: Link{RawURL: "https://www.mytestlink.com", Key: "hA5_2Vqi", Clicks: 1},
		},
		{
			name: "valid-2",
			link: Link{RawURL: "https://www.mytestlink2.com"},
			want: Link{RawURL: "https://www.mytestlink2.com", Key: "Ee9XEB_g", Clicks: 1},
		},
		{
			name: "valid-3",
			link: Link{RawURL: "https://www.mytestlink.com", Key: "my-key"},
			want: Link{RawURL: "https://www.mytestlink.com", Key: "my-key", Clicks: 1},
		},
	}

	var service Shortener

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			key, err := service.Shorten(tt.link)
			if err != nil {
				t.Fatalf("Shorten() = error: %s; want: nil", err)
			}

			gotLink, err := service.Resolve(key)
			if err != nil {
				t.Fatalf("Resolve() = error: %s; want: nil", err)
			}

			if gotLink != tt.want {
				t.Fatalf("got Link = %+v; want = %+v", gotLink, tt.want)
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	t.Parallel()

	// prepare test data with some links
	sh := NewShortener("")
	sh.links["mykey1"] = &Link{RawURL: "https://www.mytestlink1.com"}
	sh.links["mykey2"] = &Link{RawURL: "https://www.mytestlink2.com"}
	sh.links["mykey3"] = &Link{RawURL: "https://www.mytestlink3.com"}
	sh.links["mykey4"] = &Link{RawURL: "https://www.mytestlink4.com"}

	testCases := []struct {
		name string
		key  Key
		want Link
	}{
		{
			name: "Test1",
			key:  Key("mykey2"),
			want: Link{RawURL: "https://www.myupdatedlink2.com"},
		},
		{
			name: "Test2",
			key:  Key("mykey3"),
			want: Link{RawURL: "https://www.myupdatedlink3.com"},
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// update the link of a key
			err := sh.Update(tt.key, tt.want)

			if err != nil {
				t.Fatalf("got error: %v; want no error", err)
			}
			sh.muLinks.RLock()
			defer sh.muLinks.RUnlock()
			got := *sh.links[tt.key]
			if got != tt.want {
				t.Fatalf("got Link = %v; want Link = %v", got, tt.want)
			}
		})
	}
}
