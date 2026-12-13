package wecp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// DefaultTimeout is how long one request of a [Client] may take when its HTTP
// field is nil. [Client.Download] has no time limit besides its context.
const DefaultTimeout = 30 * time.Second

// FindPageSize is the page size [Find] asks for; the server caps it at its
// maxPageSize.
const FindPageSize = 200

// Fetcher gets one server path: ref is a path such as "/api/software" (or an
// absolute URL), query its parameters. It returns the body of a successful
// answer and fails on a transport error or a status of 400 or more. [Client]
// is one; a program with its own HTTP client wraps that instead.
type Fetcher interface {
	Fetch(ctx context.Context, ref string, query url.Values) ([]byte, error)
}

// Client reads one WarpEngine server anonymously. The zero value is not
// usable: set BaseURL.
type Client struct {
	// BaseURL is the address of the host application that mounts WarpEngine,
	// "https://example.org"; a trailing slash is ignored.
	BaseURL string
	// UserAgent is sent with every request when not empty.
	UserAgent string
	// HTTP is the client the requests go through; nil means one with
	// [DefaultTimeout].
	HTTP *http.Client
}

// HTTPError is an answer with a status of 400 or more.
type HTTPError struct {
	// URL is the address that was asked.
	URL string
	// Status is the HTTP status code.
	Status int
}

// Error gives the status and the address.
func (e *HTTPError) Error() string { return fmt.Sprintf("GET %s: HTTP %d", e.URL, e.Status) }

func (c *Client) resolve(ref string, query url.Values) string {
	u := ref
	if !strings.HasPrefix(ref, "http://") && !strings.HasPrefix(ref, "https://") {
		u = strings.TrimRight(c.BaseURL, "/") + "/" + strings.TrimLeft(ref, "/")
	}
	if len(query) > 0 {
		sep := "?"
		if strings.Contains(u, "?") {
			sep = "&"
		}
		u += sep + query.Encode()
	}
	return u
}

func (c *Client) open(ctx context.Context, hc *http.Client, ref string, query url.Values) (*http.Response, error) {
	if strings.TrimSpace(c.BaseURL) == "" {
		return nil, fmt.Errorf("wecp: no BaseURL")
	}
	u := c.resolve(ref, query)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	res, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 400 {
		res.Body.Close()
		return nil, &HTTPError{URL: u, Status: res.StatusCode}
	}
	return res, nil
}

func (c *Client) client() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: DefaultTimeout}
}

// Fetch gets ref with query and returns the whole body; it makes [Client] a
// [Fetcher].
func (c *Client) Fetch(ctx context.Context, ref string, query url.Values) ([]byte, error) {
	res, err := c.open(ctx, c.client(), ref, query)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	return io.ReadAll(res.Body)
}

// Search is [Search] on this server.
func (c *Client) Search(ctx context.Context, query url.Values) (*Catalog, error) {
	return Search(ctx, c, query)
}

// Find is [Find] on this server.
func (c *Client) Find(ctx context.Context, name, channel string) (*Entry, error) {
	raw, err := Find(ctx, c, name, channel)
	if err != nil {
		return nil, err
	}
	var e Entry
	if err := json.Unmarshal(raw, &e); err != nil {
		return nil, fmt.Errorf("wecp: entry %q: %w", name, err)
	}
	return &e, nil
}

// Service is [GetService] on this server.
func (c *Client) Service(ctx context.Context) (*Service, error) { return GetService(ctx, c) }

// Vocabulary returns GET /api/vocabulary (the statuses, categories and named
// tags with their labels) as the server sent it, brought to api 6.
func (c *Client) Vocabulary(ctx context.Context) (json.RawMessage, error) {
	return Get(ctx, c, "/api/vocabulary", nil)
}

// Platforms returns GET /api/platforms (the platform slugs with their names
// and kinds) as the server sent it, brought to api 6.
func (c *Client) Platforms(ctx context.Context) (json.RawMessage, error) {
	return Get(ctx, c, "/api/platforms", nil)
}

// Download writes the asset at path (a release asset's [Asset.Path]) to w and
// returns how many bytes it wrote; at most limit bytes when limit is above 0,
// and an answer longer than that fails. The request has no time limit besides
// ctx.
func (c *Client) Download(ctx context.Context, path string, w io.Writer, limit int64) (int64, error) {
	hc := *c.client()
	hc.Timeout = 0
	res, err := c.open(ctx, &hc, path, nil)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	var r io.Reader = res.Body
	if limit > 0 {
		r = io.LimitReader(res.Body, limit+1)
	}
	n, err := io.Copy(w, r)
	if err == nil && limit > 0 && n > limit {
		return n, fmt.Errorf("wecp: %s is larger than %d bytes", path, limit)
	}
	return n, err
}

// Get fetches ref with query through f and returns the JSON answer brought
// to api 6 by [Normalize]. It fails when the answer is not JSON.
func Get(ctx context.Context, f Fetcher, ref string, query url.Values) (json.RawMessage, error) {
	body, err := f.Fetch(ctx, ref, query)
	if err != nil {
		return nil, err
	}
	if !json.Valid(body) {
		return nil, fmt.Errorf("wecp: GET %s: not JSON", ref)
	}
	return Normalize(body, 0), nil
}

// Search fetches one page of GET /api/software through f. query holds the
// WECP parameters as the server takes them: q, platform, status, category,
// channel, page, per_page, tag[KEY]… The page comes back as api 6.
func Search(ctx context.Context, f Fetcher, query url.Values) (*Catalog, error) {
	body, err := Get(ctx, f, "/api/software", query)
	if err != nil {
		return nil, err
	}
	var c Catalog
	if err := json.Unmarshal(body, &c); err != nil {
		return nil, fmt.Errorf("wecp: /api/software: %w", err)
	}
	return &c, nil
}

// Find returns the whole WECP entry of the title called name, as the server
// sent it but brought to api 6 by [Normalize]. It searches the catalog for
// name and follows the pages until the entry whose software.name is exactly
// name; channel is "" or "beta".
func Find(ctx context.Context, f Fetcher, name, channel string) (json.RawMessage, error) {
	for page := 1; ; {
		q := url.Values{"q": {name}, "page": {strconv.Itoa(page)}, "per_page": {strconv.Itoa(FindPageSize)}}
		if channel != "" {
			q.Set("channel", channel)
		}
		body, err := f.Fetch(ctx, "/api/software", q)
		if err != nil {
			return nil, err
		}
		var raw struct {
			API       int               `json:"api"`
			NextPage  *int              `json:"nextPage"`
			Softwares []json.RawMessage `json:"softwares"`
		}
		if err := json.Unmarshal(body, &raw); err != nil {
			return nil, fmt.Errorf("wecp: /api/software: %w", err)
		}
		for _, e := range raw.Softwares {
			var probe struct {
				Software struct {
					Name string `json:"name"`
				} `json:"software"`
			}
			if json.Unmarshal(e, &probe) == nil && probe.Software.Name == name {
				return Normalize(e, raw.API), nil
			}
		}
		if raw.NextPage == nil || *raw.NextPage <= page {
			return nil, fmt.Errorf("no title named %q in the catalog", name)
		}
		page = *raw.NextPage
	}
}

// GetService fetches and decodes GET /api/service through f, with its feeds
// read by [ReadFeeds]. It fails when the answer is not JSON or names another
// engine than warp_engine. A server older than WarpEngine 0.5 answers 404.
func GetService(ctx context.Context, f Fetcher) (*Service, error) {
	body, err := f.Fetch(ctx, "/api/service", nil)
	if err != nil {
		return nil, err
	}
	return DecodeService(body)
}

// DecodeService decodes the body of a GET /api/service answer: the typed
// fields, the feeds by [ReadFeeds], and Raw the body itself. It fails when
// the body is not JSON or names another engine than warp_engine.
func DecodeService(body []byte) (*Service, error) {
	var s Service
	if err := json.Unmarshal(body, &s); err != nil {
		return nil, fmt.Errorf("/api/service: not JSON: %w", err)
	}
	if s.Engine != "" && s.Engine != "warp_engine" {
		return nil, fmt.Errorf("/api/service: engine %q is not warp_engine", s.Engine)
	}
	s.Raw = body
	s.Feeds = ReadFeeds(body, s.API.Version)
	return &s, nil
}
