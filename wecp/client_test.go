package wecp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func server(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return &Client{BaseURL: srv.URL, UserAgent: "wecp-test"}
}

func TestSearchNormalizesAnOldPage(t *testing.T) {
	c := server(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/software" || r.URL.Query().Get("platform") != "c64" || r.Header.Get("User-Agent") != "wecp-test" {
			t.Errorf("request %s %v", r.URL, r.Header)
		}
		fmt.Fprint(w, `{"api":5,"page":1,"total":1,"softwares":[{"software":{"name":"x","title":"X"},
		 "latestRelease":{"version":"1.0.0","assets":[{"kind":"cartridge","path":"/file/x/1.0.0/x.prg"}]}}]}`)
	})
	page, err := c.Search(context.Background(), map[string][]string{"platform": {"c64"}})
	if err != nil {
		t.Fatal(err)
	}
	e := page.Softwares[0]
	if page.Total != 1 || e.Software.Title != "X" || e.LatestRelease.Assets[0].Kind != KindPackage {
		t.Errorf("page = %+v", page)
	}
}

func TestFindFollowsPages(t *testing.T) {
	c := server(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("page") {
		case "1":
			fmt.Fprint(w, `{"api":11,"nextPage":2,"softwares":[{"software":{"name":"xy"}}]}`)
		default:
			fmt.Fprint(w, `{"api":11,"nextPage":null,"softwares":[{"software":{"name":"x","tags":{"origin":"ttg"}},"releases":[{"version":"2.0.0"}]}]}`)
		}
	})
	e, err := c.Find(context.Background(), "x", "")
	if err != nil {
		t.Fatal(err)
	}
	if e.Software.Name != "x" || e.Software.Tags["origin"] != "ttg" || e.Releases[0].Version != "2.0.0" {
		t.Errorf("entry = %+v", e)
	}
	if _, err := c.Find(context.Background(), "z", ""); err == nil || !strings.Contains(err.Error(), `"z"`) {
		t.Errorf("missing title: %v", err)
	}
}

func TestDownloadAndErrors(t *testing.T) {
	c := server(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/file/x.prg" {
			w.Write([]byte("0123456789"))
			return
		}
		http.NotFound(w, r)
	})
	var buf bytes.Buffer
	if n, err := c.Download(context.Background(), "/file/x.prg", &buf, 0); err != nil || n != 10 || buf.String() != "0123456789" {
		t.Errorf("download = %d %v %q", n, err, buf.String())
	}
	if _, err := c.Download(context.Background(), "/file/x.prg", &bytes.Buffer{}, 4); err == nil {
		t.Error("the limit did not hold")
	}
	_, err := c.Vocabulary(context.Background())
	var he *HTTPError
	if !errors.As(err, &he) || he.Status != 404 {
		t.Errorf("404 = %v", err)
	}
	if _, err := (&Client{}).Platforms(context.Background()); err == nil {
		t.Error("no BaseURL did not fail")
	}
}
