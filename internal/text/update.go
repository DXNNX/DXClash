// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package text

const (
	// Tags, not releases: a tag is pushed with every version, while a release
	// has to be published by hand, and the app must not go quiet when one is
	// missing.
	UpdateAPIBase      = "https://api.github.com/repos/DXNNX/DXClash"
	UpdateAPITags      = "/git/matching-refs/tags/"
	UpdateAPITagObject = "/git/tags/%s"

	// The page for one tag, which shows its annotation.
	UpdateWebTag = "https://github.com/DXNNX/DXClash/releases/tag/%s"

	UpdateUserAgent = "DXClash/%s"
	UpdateAccept    = "application/vnd.github+json"

	TagObjectType = "tag"

	HeaderUserAgent = "User-Agent"
	HeaderAccept    = "Accept"
)

const (
	ErrUpdateStatus  = "the GitHub API answered %d"
	ErrUpdateRequest = "build the update request: %w"
	ErrUpdateDecode  = "read the GitHub API answer: %w"
	ErrUpdateNoTag   = "the repository has no readable version tag"
)

const (
	LogUpdateChecking = "[UPDATE] Asking GitHub for the latest tag"
	LogUpdateNoNotes  = "[UPDATE] Tag %s carries no annotation: showing it without notes"
	LogUpdateFailed   = "[UPDATE] Could not check for updates: %v"
	LogUpdateCurrent  = "[UPDATE] Running %s, latest is %s: up to date"
	LogUpdateFound    = "[UPDATE] Running %s, latest is %s: an update is available"
)

const (
	DlgTitleUpdate = "Update Available"
	DlgUpdateBody  = "DXClash %s is out. You are running %s.\n\n%s"
	DlgUpdateOpen  = "Open GitHub"
	DlgUpdateLater = "Later"

	UpdateNoNotes = "Open GitHub to see what changed and download it."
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

const (
	UITabInfo = "Info"

	UIInfoVersion = "Version %s"
	UIInfoTagline = "Clash of Clans farming bot for MuMu Player and BlueStacks."

	UIInfoGitHubLabel  = "Source code, releases and issues:"
	UIInfoGitHubButton = "Open GitHub"
	UIInfoGitHubURL    = "https://github.com/DXNNX/DXClash"

	UIInfoDiscord       = "Discord: %s"
	UIInfoDiscordHandle = "@DXNNXCH"

	UIInfoCheckButton  = "Check for Updates"
	UIInfoChecking     = "Checking..."
	UIInfoUpToDate     = "You are running the latest version (%s)."
	UIInfoCheckFailed  = "Could not reach GitHub. Check your connection and try again."
	DlgTitleUpToDate   = "No Update"
	DlgTitleCheckError = "Check Failed"

	UIInfoCopyright = "Copyright (c) 2026 DXNNX. All rights reserved."
)

const RefTagsPrefix = "refs/tags/"
