package link

import "testing"

// benchmark resolve method of the Shortener.
func BenchmarkResolve(b *testing.B) {
	sh := NewShortener("")
	sh.links["mykey1"] = &Link{RawURL: "http://www.mylink1.com"}
	sh.links["mykey2"] = &Link{RawURL: "http://www.mylink2.com"}
	sh.links["mykey3"] = &Link{RawURL: "http://www.mylink3.com"}

	for b.Loop() {
		sh.Resolve("mykey1")
	}
}
