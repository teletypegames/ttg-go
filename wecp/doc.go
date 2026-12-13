// Package wecp reads WECP, the WarpEngine Catalog Protocol: the public, read
// side of a WarpEngine server's API (/api/service, /api/software and the
// lists beside it) that the stores, the site and the tools use. It needs no
// token.
//
// # Reading
//
// A [Client] talks to one server. Every call goes through the [Fetcher]
// interface, so a program with its own HTTP client (one that signs in, or
// rebases paths) gives that instead to the functions [Search], [Find],
// [GetService] and [Get]:
//
//	c := &wecp.Client{BaseURL: "https://example.org"}
//	page, err := c.Search(ctx, url.Values{"platform": {"c64"}, "q": {"tetris"}})
//
// # Versions
//
// Every answer is read as WECP api 6 ([API]): an engine before WarpEngine 6.0
// calls the asset kind package cartridge and a title's links externalLinks,
// and [Normalize] renames both. The service descriptor is read as api 9
// ([FeedsAPI]) by [NormalizeService] and [ReadFeeds]. A newer engine's extra
// fields do not disturb the reader: the types here type only the fields a
// reader needs, and the WECP page of the WarpEngine documentation is the
// whole contract.
//
// The module is tagged with its folder as prefix: wecp/v1.0.0.
package wecp
