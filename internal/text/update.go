// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package text

const (
	UpdateAPILatest = "https://api.github.com/repos/DXNNX/DXClash/releases/latest"
	UpdateUserAgent = "DXClash/%s"
	UpdateAccept    = "application/vnd.github+json"

	HeaderUserAgent = "User-Agent"
	HeaderAccept    = "Accept"
)

const (
	ErrUpdateStatus  = "the release API answered %d"
	ErrUpdateRequest = "build the update request: %w"
	ErrUpdateDecode  = "read the release API answer: %w"
	ErrUpdateNoTag   = "the latest release has no tag"
)

const (
	LogUpdateChecking = "[UPDATE] Asking GitHub for the latest release"
	LogUpdateFailed   = "[UPDATE] Could not check for updates: %v"
	LogUpdateCurrent  = "[UPDATE] Running %s, latest is %s: up to date"
	LogUpdateFound    = "[UPDATE] Running %s, latest is %s: an update is available"
)

const (
	DlgTitleUpdate = "Update Available"
	DlgUpdateBody  = "DXClash %s is out. You are running %s.\n\n%s"
	DlgUpdateOpen  = "Open GitHub"
	DlgUpdateLater = "Later"

	UpdateNoNotes = "Open GitHub to download it."
)

const (
	VersionPrefix      = "v"
	VersionSeparator   = "."
	VersionSuffixStart = "-+"
)

const (
	UpdateNotesCut      = "..."
	LogUpdateBadURL     = "[UPDATE] The release URL %q is not usable: %v"
	LogUpdateOpenFailed = "[UPDATE] Could not open the browser: %v"
)

const (
	CRLF = "\r\n"
	LF   = "\n"
)
