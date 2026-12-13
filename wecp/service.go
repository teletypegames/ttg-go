package wecp

import "encoding/json"

// Service is the descriptor of GET /api/service: what the server is and
// what it offers. Only the fields a reader needs are typed; Raw keeps the
// whole answer. It reads WECP api 8 and 9 alike: api 9 adds the audience,
// capabilities and version of every feed ([Feed]).
type Service struct {
	// Engine is "warp_engine".
	Engine string `json:"engine"`
	// Version is the engine version, "5.5.3".
	Version string `json:"version"`
	// API holds the WECP shape version and the catalog page sizes.
	API struct {
		Version int `json:"version"`
		Catalog struct {
			PageSize    int `json:"pageSize"`
			MaxPageSize int `json:"maxPageSize"`
		} `json:"catalog"`
	} `json:"api"`
	// Admin points at the Admin API, or is nil while the host has it off.
	Admin *Admin `json:"admin"`
	// Feeds are the public feeds the descriptor lists, read by [ReadFeeds].
	Feeds []Feed `json:"-"`
	// Raw is the descriptor exactly as the server sent it.
	Raw json.RawMessage `json:"-"`
}

// Admin is the "admin" block of [Service]: where the Admin API lives.
type Admin struct {
	// Version is the Admin API version (2 from WarpEngine 6.0).
	Version int `json:"version"`
	// URL is the base address of the Admin API.
	URL string `json:"url"`
	// OpenAPIURL is the address of its OpenAPI 3.1 document.
	OpenAPIURL string `json:"openapiUrl"`
	// MCPURL is the engine's own MCP endpoint, or "" while that is off.
	MCPURL string `json:"mcpUrl"`
}

// FeedsAPI is the first WECP version whose descriptor gives every feed its
// audience, capabilities and contract version.
const FeedsAPI = 9

// Feed capabilities, in the order the descriptor lists them
// ([Feed.Capabilities]).
const (
	// CapabilityStatic: the feed writes files (a directory).
	CapabilityStatic = "static"
	// CapabilityDynamic: the feed answers requests.
	CapabilityDynamic = "dynamic"
	// CapabilityPushing: the feed sends changes to others.
	CapabilityPushing = "pushing"
	// CapabilityReceiving: the feed takes changes from others.
	CapabilityReceiving = "receiving"
)

// Feed is one public feed of [Service]: a way the catalog leaves the engine
// (wecp, directory, assembly64, forks, activity_pub or a host's own type).
type Feed struct {
	// Key is the feed key, by default its type.
	Key string `json:"key"`
	// Type is the feed type.
	Type string `json:"type"`
	// Audience is who may read it, "public"; empty below [FeedsAPI].
	Audience string `json:"audience,omitempty"`
	// Capabilities are a subset of [CapabilityStatic], [CapabilityDynamic],
	// [CapabilityPushing] and [CapabilityReceiving]; empty below [FeedsAPI].
	Capabilities []string `json:"capabilities"`
	// Version is the version of the feed's own contract (wecp: the api
	// number, directory: 2, the others from 1), or nil below [FeedsAPI].
	Version *int `json:"version"`
	// Platforms are the platforms it carries; empty for every platform.
	Platforms []string `json:"platforms"`
}

// ReadFeeds decodes the feeds list of a /api/service answer of WECP version
// api. It is tolerant: a feed that is not an object is skipped and a field of
// an unexpected type is left empty. Below [FeedsAPI] every feed has empty
// capabilities, no audience and a nil version, whatever the answer says.
func ReadFeeds(body []byte, api int) []Feed {
	var top struct {
		Feeds []json.RawMessage `json:"feeds"`
	}
	if json.Unmarshal(body, &top) != nil {
		return nil
	}
	feeds := []Feed{}
	for _, item := range top.Feeds {
		fields := map[string]json.RawMessage{}
		if json.Unmarshal(item, &fields) != nil {
			continue
		}
		f := Feed{Capabilities: stringList(fields["capabilities"]), Platforms: stringList(fields["platforms"])}
		_ = json.Unmarshal(fields["key"], &f.Key)
		_ = json.Unmarshal(fields["type"], &f.Type)
		_ = json.Unmarshal(fields["audience"], &f.Audience)
		var version int
		if raw := fields["version"]; string(raw) != "null" && json.Unmarshal(raw, &version) == nil {
			f.Version = &version
		}
		if api < FeedsAPI {
			f.Audience, f.Capabilities, f.Version = "", []string{}, nil
		}
		feeds = append(feeds, f)
	}
	return feeds
}

// stringList reads a JSON array of strings, skipping items that are not
// strings; anything else is an empty list.
func stringList(raw json.RawMessage) []string {
	var items []json.RawMessage
	out := []string{}
	if json.Unmarshal(raw, &items) != nil {
		return out
	}
	for _, item := range items {
		var s string
		if json.Unmarshal(item, &s) == nil {
			out = append(out, s)
		}
	}
	return out
}
