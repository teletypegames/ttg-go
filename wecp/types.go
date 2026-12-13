package wecp

// Catalog is one page of GET /api/software (WECP api 6; an older engine's
// page is brought to it by [Normalize] first).
type Catalog struct {
	// API is the envelope version, 6 from WarpEngine 6.0 on.
	API int `json:"api"`
	// Page is this page, from 1.
	Page int `json:"page"`
	// PerPage is the page size the server used.
	PerPage int `json:"perPage"`
	// Total counts the matching titles on every page.
	Total int `json:"total"`
	// TotalPages is the number of pages.
	TotalPages int `json:"totalPages"`
	// NextPage is the next page, or nil on the last one.
	NextPage *int `json:"nextPage"`
	// Softwares are the entries of this page.
	Softwares []Entry `json:"softwares"`
}

// Entry is one title of the catalog with its releases.
type Entry struct {
	// Software is the title itself.
	Software Software `json:"software"`
	// Releases are its releases, newest first.
	Releases []Release `json:"releases"`
	// LatestRelease is the newest stable release (with channel=beta, the
	// newest of stable and beta), or nil.
	LatestRelease *Release `json:"latestRelease"`
	// WebPlayableRelease is LatestRelease when it has an "html" asset.
	WebPlayableRelease *Release `json:"webPlayableRelease"`
	// TotalDownloads counts every download of every release.
	TotalDownloads int `json:"totalDownloads"`
}

// Software is the "software" object of an [Entry]; only the fields a summary
// needs are typed.
type Software struct {
	// ID is the record id, the one the Admin API takes.
	ID int `json:"id"`
	// Name is the key of the title.
	Name string `json:"name"`
	// Title is its display name.
	Title string `json:"title"`
	// Author is who made it.
	Author string `json:"author"`
	// Desc is the short description.
	Desc string `json:"desc"`
	// Platform is the platform slug.
	Platform string `json:"platform"`
	// Status is a status key of the vocabulary.
	Status string `json:"status"`
	// Category is a category key of the vocabulary, or nil.
	Category *string `json:"category"`
	// Highlighted says whether the server features it.
	Highlighted bool `json:"highlighted"`
	// Tags are its named tags, tag key → value key, only the set ones
	// (WarpEngine 11.6; empty on an older engine).
	Tags map[string]string `json:"tags,omitempty"`
}

// Release is a release of an [Entry]; only the fields a summary needs are typed.
type Release struct {
	// ID is the record id.
	ID int `json:"id"`
	// Version is "1.0.0" or "1.1.0-beta.1".
	Version string `json:"version"`
	// Channel is "stable" or "beta".
	Channel string `json:"channel"`
	// Assets are the files of the release.
	Assets []Asset `json:"assets"`
}

// Asset is one file of a [Release].
type Asset struct {
	// Kind is the asset kind: html, package, win_x64, source, … ([KindPackage]
	// was cartridge before WECP api 6).
	Kind string `json:"kind"`
	// Path is the server path to hand to /api/download.
	Path string `json:"path"`
}
