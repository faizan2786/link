// Note: These tests need to be run with the `-race` flag

package link

import (
	"sync"
	"testing"
)

// test to check if Resolve method has any race conditions
func TestShortenRace(t *testing.T) {

	sh := NewShortener("www.mylink.com")
	testLink := Link{RawURL: "http://www.mylink1.com"}

	wg := &sync.WaitGroup{}
	numRequests := 10000
	for range numRequests {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sh.Shorten(testLink)
		}()
	}
	wg.Wait()
}

// test to check if Resolve method has any race conditions
func TestResolveRace(t *testing.T) {

	sh := NewShortener("")
	sh.links["mykey1"] = &Link{RawURL: "http://www.mylink1.com"}
	sh.links["mykey2"] = &Link{RawURL: "http://www.mylink2.com"}
	sh.links["mykey3"] = &Link{RawURL: "http://www.mylink3.com"}

	wg := &sync.WaitGroup{}

	numRequests := 1000000
	for range numRequests {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sh.Resolve("mykey1")
		}()
	}

	wg.Wait()

	// check the clicks on "mykey1"
	got := sh.links["mykey1"].Clicks
	if got != uint64(numRequests) {
		t.Fatalf("got Clicks = %d; want = %d", got, numRequests)
	}
}
