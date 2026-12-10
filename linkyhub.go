// Package linkyhub is the official Go client for the Linky Hub API.
//
//	lh, err := linkyhub.New(os.Getenv("LINKYHUB_API_KEY"))
//	page, _, err := lh.ProductsAPI.ProductsList(ctx).Limit(50).Execute()
//
// The generated operations and models live in the api subpackage; Client embeds
// *api.APIClient so every API group (ProductsAPI, OrdersAPI, ...) is a field.
package linkyhub

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/linky-hub/linkyhub-go/api"
)

// Version of this SDK, sent in the User-Agent.
const Version = "0.1.0"

// DefaultBaseURL is the production API.
const DefaultBaseURL = "https://linkyhub.net/api/v3"

// Client is a Linky Hub API client.
type Client struct {
	*api.APIClient
}

type options struct {
	baseURL    string
	maxRetries int
	httpClient *http.Client
}

// Option configures New.
type Option func(*options)

// WithBaseURL overrides the API base URL.
func WithBaseURL(u string) Option { return func(o *options) { o.baseURL = strings.TrimRight(u, "/") } }

// WithMaxRetries sets how often 429 and 5xx answers are retried (default 3, 0 turns it off).
func WithMaxRetries(n int) Option { return func(o *options) { o.maxRetries = n } }

// WithHTTPClient uses your own http.Client; its Transport is wrapped for retries.
func WithHTTPClient(c *http.Client) Option { return func(o *options) { o.httpClient = c } }

// New returns a client authenticated with a personal API key (ak_...) or an OAuth access token.
func New(apiKey string, opts ...Option) (*Client, error) {
	if apiKey == "" {
		return nil, errors.New("linkyhub: api key is empty")
	}
	o := options{baseURL: DefaultBaseURL, maxRetries: 3, httpClient: &http.Client{Timeout: 60 * time.Second}}
	for _, opt := range opts {
		opt(&o)
	}
	hc := *o.httpClient
	base := hc.Transport
	if base == nil {
		base = http.DefaultTransport
	}
	hc.Transport = &retryTransport{base: base, maxRetries: o.maxRetries}

	cfg := api.NewConfiguration()
	cfg.Servers = api.ServerConfigurations{{URL: o.baseURL}}
	cfg.HTTPClient = &hc
	cfg.UserAgent = "linkyhub-go/" + Version
	cfg.AddDefaultHeader("Authorization", "Bearer "+apiKey)
	return &Client{api.NewAPIClient(cfg)}, nil
}

// retryTransport retries 429 and 5xx answers, waiting for Retry-After when given.
type retryTransport struct {
	base       http.RoundTripper
	maxRetries int
	sleep      func(time.Duration) // for tests
}

func (t *retryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var body []byte
	if req.Body != nil && req.GetBody == nil {
		b, err := io.ReadAll(req.Body)
		req.Body.Close()
		if err != nil {
			return nil, err
		}
		body = b
	}
	for attempt := 0; ; attempt++ {
		r := req
		if attempt > 0 || body != nil {
			r = req.Clone(req.Context())
			if body != nil {
				r.Body = io.NopCloser(bytes.NewReader(body))
			} else if req.GetBody != nil {
				b, err := req.GetBody()
				if err != nil {
					return nil, err
				}
				r.Body = b
			}
		}
		resp, err := t.base.RoundTrip(r)
		if err != nil || attempt >= t.maxRetries || !retryable(resp.StatusCode) {
			return resp, err
		}
		wait := backoff(attempt, resp.Header.Get("Retry-After"))
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if t.sleep != nil {
			t.sleep(wait)
			continue
		}
		timer := time.NewTimer(wait)
		select {
		case <-req.Context().Done():
			timer.Stop()
			return nil, req.Context().Err()
		case <-timer.C:
		}
	}
}

func retryable(status int) bool {
	return status == 429 || status == 500 || status == 502 || status == 503 || status == 504
}

func backoff(attempt int, retryAfter string) time.Duration {
	if s, err := strconv.Atoi(strings.TrimSpace(retryAfter)); err == nil && s >= 0 {
		return time.Duration(s) * time.Second
	}
	if t, err := http.ParseTime(retryAfter); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
		return 0
	}
	return time.Duration(500<<attempt) * time.Millisecond
}
