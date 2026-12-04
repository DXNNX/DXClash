// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

// Package update asks GitHub whether a newer version of DXClash has been
// tagged.
//
// Tags are the source of truth, not releases: every version is pushed as an
// annotated tag, while publishing a release is a manual step that can be
// forgotten. The tag's annotation is the changelog the app shows.
//
// Nothing about the machine or the user is sent: the request carries only the
// version being run, in the User-Agent, so the check cannot identify anyone.
package update

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"dxclash/internal/text"
	"dxclash/internal/version"
)

const timeout = 10 * time.Second

// Release is a tagged version of DXClash and what changed in it.
type Release struct {
	Tag   string // v1.2.3
	Notes string // the tag's annotation
	URL   string // the page for this tag on GitHub
}

// ref is one entry of the matching-refs listing.
type ref struct {
	Ref    string `json:"ref"`
	Object struct {
		SHA  string `json:"sha"`
		Type string `json:"type"`
	} `json:"object"`
}

// tagObject is an annotated tag, which carries the message.
type tagObject struct {
	Tag     string `json:"tag"`
	Message string `json:"message"`
}

// Latest returns the highest version tag in the repository.
func Latest(ctx context.Context) (Release, error) {
	return latestFrom(ctx, text.UpdateAPIBase)
}

func latestFrom(ctx context.Context, api string) (Release, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var refs []ref
	if err := get(ctx, api+text.UpdateAPITags, &refs); err != nil {
		return Release{}, err
	}

	name, sha, kind := highest(refs)
	if name == "" {
		return Release{}, fmt.Errorf(text.ErrUpdateNoTag)
	}

	r := Release{Tag: name, URL: fmt.Sprintf(text.UpdateWebTag, name)}

	// A lightweight tag points straight at a commit and carries no message,
	// so there are no notes to show. That is not an error.
	if kind != text.TagObjectType {
		log.Printf(text.LogUpdateNoNotes, name)
		return r, nil
	}
	var obj tagObject
	if err := get(ctx, api+fmt.Sprintf(text.UpdateAPITagObject, sha), &obj); err != nil {
		log.Printf(text.LogUpdateNoNotes, name)
		return r, nil
	}
	r.Notes = strings.TrimSpace(obj.Message)
	return r, nil
}

// highest picks the greatest version among the refs, ignoring any tag that is
// not a version number.
func highest(refs []ref) (name, sha, kind string) {
	for _, f := range refs {
		n := strings.TrimPrefix(f.Ref, text.RefTagsPrefix)
		if _, ok := parse(n); !ok {
			continue
		}
		if name == "" || Newer(name, n) {
			name, sha, kind = n, f.Object.SHA, f.Object.Type
		}
	}
	return name, sha, kind
}

func get(ctx context.Context, url string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf(text.ErrUpdateRequest, err)
	}
	req.Header.Set(text.HeaderUserAgent, fmt.Sprintf(text.UpdateUserAgent, version.Current))
	req.Header.Set(text.HeaderAccept, text.UpdateAccept)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf(text.ErrUpdateStatus, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf(text.ErrUpdateDecode, err)
	}
	return nil
}

// Check reports the latest version when it is newer than this build. An
// unreachable or unreadable API is not an error the user should see: the
// caller is told there is no update and the reason goes to the log.
func Check(ctx context.Context) (Release, bool) {
	return checkFrom(ctx, text.UpdateAPIBase)
}

func checkFrom(ctx context.Context, api string) (Release, bool) {
	log.Print(text.LogUpdateChecking)
	r, err := latestFrom(ctx, api)
	if err != nil {
		log.Printf(text.LogUpdateFailed, err)
		return Release{}, false
	}
	if !Newer(version.Current, r.Tag) {
		log.Printf(text.LogUpdateCurrent, version.Current, r.Tag)
		return Release{}, false
	}
	log.Printf(text.LogUpdateFound, version.Current, r.Tag)
	return r, true
}

// Newer reports whether want is a later version than have. Both may carry a
// leading "v". A version that cannot be parsed is never treated as newer, so a
// malformed tag on GitHub cannot nag everyone to upgrade.
func Newer(have, want string) bool {
	h, okH := parse(have)
	w, okW := parse(want)
	if !okH || !okW {
		return false
	}
	for i := range w {
		switch {
		case w[i] > h[i]:
			return true
		case w[i] < h[i]:
			return false
		}
	}
	return false
}

const parts = 3

// parse turns "v1.2.3" into {1, 2, 3}. Anything after the patch number, such
// as a "-rc1" suffix, is ignored; missing parts count as zero.
func parse(v string) ([parts]int, bool) {
	var out [parts]int
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, text.VersionPrefix)
	if v == "" {
		return out, false
	}
	if i := strings.IndexAny(v, text.VersionSuffixStart); i >= 0 {
		v = v[:i]
	}
	fields := strings.Split(v, text.VersionSeparator)
	if len(fields) > parts {
		return out, false
	}
	for i, f := range fields {
		n, err := strconv.Atoi(f)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}
