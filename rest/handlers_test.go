package rest

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/faizan2786/link"
)

// test health check handler
func TestHealthCheck(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	response := httptest.NewRecorder() // a fake response write to capture the handler's response
	HealthCheckHandler(response, request)

	// test the status code
	if response.Code != http.StatusOK {
		t.Fatalf("got status code = %d; want code = %d", response.Code, http.StatusOK)
	}

	// test the response
	if got := response.Body.String(); !strings.Contains(got, "OK") {
		t.Fatalf("got response = %q; want contains = %q", got, "OK")
	}
}

// test shorten handler

func TestShorten(t *testing.T) {

	body := strings.NewReader("url=http://www.mytesturl.com&key=mytestkey")

	// prepare a post request
	request := httptest.NewRequest(http.MethodPost, "/", body)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	response := httptest.NewRecorder() // a fake response write to capture the handler's response

	// create a shorten handler
	sh := link.NewShortener("")
	lg := slog.New(slog.DiscardHandler)
	handler := ShortenHandler(lg, sh)

	// call the handler
	handler.ServeHTTP(response, request)

	// test the status code
	if response.Code != http.StatusCreated {
		t.Fatalf("got status code = %d; want code = %d", response.Code, http.StatusCreated)
	}

	// test the response
	if got := response.Body.String(); !strings.Contains(got, "mytestkey") {
		t.Fatalf("got response = %q; want contains = %q", got, "mytestkey")
	}
}

func TestShorten_JSON(t *testing.T) {

	body := strings.NewReader(`{"url":"http://www.mytesturl.com","key":"mytestkey"}`)

	// prepare a post request
	request := httptest.NewRequest(http.MethodPost, "/", body)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder() // a fake response write to capture the handler's response

	// create a shorten handler
	sh := link.NewShortener("")
	lg := slog.New(slog.DiscardHandler)
	handler := ShortenHandler(lg, sh)

	// call the handler
	handler.ServeHTTP(response, request)

	// test the status code
	if response.Code != http.StatusCreated {
		t.Fatalf("got status code = %d; want code = %d", response.Code, http.StatusCreated)
	}

	// test the response
	if got := response.Body.String(); !strings.Contains(got, "mytestkey") {
		t.Fatalf("got response = %q; want contains = %q", got, "mytestkey")
	}
}

// test resolve handler
func TestResolve(t *testing.T) {

	// Create a shortener with a shortened link
	sh := link.NewShortener("")
	lg := slog.New(slog.DiscardHandler)

	testLink := link.Link{
		RawURL: "http://www.mytesturl.com",
		Key:    "mytestkey",
	}
	sh.Shorten(testLink)

	// prepare a get request with the above key in the path
	request := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	request.SetPathValue("key", "mytestkey")

	response := httptest.NewRecorder()
	handler := ResolveHandler(lg, sh)

	// call the handler
	handler.ServeHTTP(response, request)

	// test the status code (should be 302 Found for redirect)
	if response.Code != http.StatusFound {
		t.Fatalf("got status code = %d; want code = %d", response.Code, http.StatusFound)
	}

	// test the redirect location
	if got := response.Header().Get("Location"); got != "http://www.mytesturl.com" {
		t.Fatalf("got redirect location = %q; want = %q", got, "http://www.mytesturl.com")
	}
}

// test update handler
func TestUpdate(t *testing.T) {

	// Create a shortener with a shortened link
	sh := link.NewShortener("")
	lg := slog.New(slog.DiscardHandler)

	testLink := link.Link{
		RawURL: "http://www.mytesturl.com",
		Key:    "mytestkey",
	}
	sh.Shorten(testLink)

	// prepare a PUT request with the above key in the path and new url in the body
	body := strings.NewReader("url=http://www.myupdatedlink.com")
	request := httptest.NewRequest(http.MethodPut, "/", body)
	request.SetPathValue("key", "mytestkey")
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	response := httptest.NewRecorder()

	// call the handler
	handler := UpdateHandler(lg, sh)
	handler.ServeHTTP(response, request)

	// test the status code (should be 302 Found for redirect)
	if response.Code != http.StatusOK {
		t.Fatalf("got status code = %d; want code = %d", response.Code, http.StatusOK)
	}
}
