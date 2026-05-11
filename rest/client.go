package rest

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/faizan2786/link"
)

type ClientOptions struct {
	Timeout time.Duration
}

// return options with default values
func DefaultOptions() ClientOptions {
	op := ClientOptions{}
	return withDefaults(op)
}

// set zero-value/invalid options to default values
func withDefaults(op ClientOptions) ClientOptions {
	if op.Timeout <= 0 {
		op.Timeout = 5 * time.Second
	}
	return op
}

type Client struct {
	client     *http.Client
	serverAddr string
}

func NewClient(serverURL string, opts ClientOptions) *Client {

	opts = withDefaults(opts)

	// define a http client with desired properties
	client := &http.Client{
		// DISABLE client from following http redirects (so it returns the response as-is)
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Timeout: opts.Timeout, // set the request timeout
	}
	return &Client{
		client:     client,
		serverAddr: serverURL,
	}
}

func (c *Client) HealthCheck(ctx context.Context) error {

	// prepare a http GET request
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.serverAddr, http.NoBody)
	if err != nil {
		return fmt.Errorf("health-check: creating a new http request: %w", err)
	}

	res, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("health-check: sending request: %w", err)
	}
	defer res.Body.Close()
	io.Copy(io.Discard, res.Body) // drain the response body so the connection can be reused

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("health-check: got response status = %v; want status = %d", res.StatusCode, http.StatusOK)
	}

	return nil
}

func (c *Client) Shorten(ctx context.Context, ln link.Link) (link.Key, error) {

	// prepare the request body
	params := url.Values{}
	params.Set("url", ln.RawURL)
	if !ln.Key.Empty() {
		params.Set("key", string(ln.Key))
	}
	body := strings.NewReader(params.Encode())

	// prepare the server endpoint for the request
	endpointURL, err := url.JoinPath(c.serverAddr, "shorten")
	if err != nil {
		return "", fmt.Errorf("shorten: building endpoint URL: %w", err)
	}

	// prepare the POST request using the body
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpointURL, body)
	if err != nil {
		return "", fmt.Errorf("shorten: creating a new http request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	res, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("shorten: sending request: %w", err)
	}
	defer res.Body.Close()

	// read the response
	// (limit the reading size to avoid reading very large bad responses - max. key size is 8 bytes)
	rawBytes, err := io.ReadAll(io.LimitReader(res.Body, 100))
	if err != nil {
		return "", fmt.Errorf("shorten: reading response: %w", err)
	}

	if res.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("shorten: got response = %s, status = %d; want status = %d", rawBytes, res.StatusCode, http.StatusCreated)
	}

	key := string(rawBytes)
	return link.Key(key), nil
}

func (c *Client) Resolve(ctx context.Context, key link.Key) (link.Link, error) {
	if key.Empty() {
		return link.Link{}, errors.New("resolve: key can not be empty")
	}

	// prepare the server endpoint for the request
	endpointURL, err := url.JoinPath(c.serverAddr, "resolve", string(key))
	if err != nil {
		return link.Link{}, fmt.Errorf("resolve: building endpoint URL: %w", err)
	}

	// prepare a http GET request
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpointURL, http.NoBody)
	if err != nil {
		return link.Link{}, fmt.Errorf("resolve: creating a new http request: %w", err)
	}

	res, err := c.client.Do(req)
	if err != nil {
		return link.Link{}, fmt.Errorf("resolve: sending request: %w", err)
	}
	defer res.Body.Close()

	// read the response
	rawBytes, err := io.ReadAll(io.LimitReader(res.Body, 1<<10)) // read response size up to 1KB
	if err != nil {
		return link.Link{}, fmt.Errorf("resolve: reading response: %v", err)
	}
	if res.StatusCode != http.StatusFound {
		return link.Link{}, fmt.Errorf("resolve: got response = %s, status = %d; want status = %d", rawBytes, res.StatusCode, http.StatusFound)
	}

	// extract the redirection URL (i.e. the link)
	url := res.Header.Get("Location")
	return link.Link{RawURL: url, Key: key}, nil
}

func (c *Client) Update(ctx context.Context, key link.Key, ln link.Link) error {
	if key.Empty() {
		return errors.New("update: key can not be empty")
	}

	// prepare the request body
	params := url.Values{}
	params.Set("url", ln.RawURL)
	body := strings.NewReader(params.Encode())

	// prepare the server endpoint for the request
	endpointURL, err := url.JoinPath(c.serverAddr, "update", string(key))
	if err != nil {
		return fmt.Errorf("update: building endpoint URL: %w", err)
	}

	// prepare the PUT request using the body
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, endpointURL, body)
	if err != nil {
		return fmt.Errorf("update: creating a new http request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	res, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("update: sending request: %w", err)
	}
	defer res.Body.Close()

	// read the response
	rawBytes, err := io.ReadAll(io.LimitReader(res.Body, 1<<10)) // read response size up to 1KB
	if err != nil {
		return fmt.Errorf("update: reading response: %w", err)
	}

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("update: got response = %s, status = %d; want status = %d", rawBytes, res.StatusCode, http.StatusOK)
	}

	return nil
}
