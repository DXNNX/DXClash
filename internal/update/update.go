// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

// Package update asks GitHub whether a newer release of DXClash exists.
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

// Release is the part of a GitHub release the app shows.
type Release struct {
	Tag   string `json:"tag_name"`
	Name  string `json:"name"`
	Notes string `json:"body"`
	URL   string `json:"html_url"`
}

// Latest returns the newest published release.
func Latest(ctx context.Context) (Release, error) {
	return latestFrom(ctx, text.UpdateAPILatest)
}

func latestFrom(ctx context.Context, url string) (Release, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Release{}, fmt.Errorf(text.ErrUpdateRequest, err)
	}
	req.Header.Set(text.HeaderUserAgent, fmt.Sprintf(text.UpdateUserAgent, version.Current))
	req.Header.Set(text.HeaderAccept, text.UpdateAccept)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Release{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf(text.ErrUpdateStatus, resp.StatusCode)
	}
	var r Release
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return Release{}, fmt.Errorf(text.ErrUpdateDecode, err)
	}
	if strings.TrimSpace(r.Tag) == "" {
		return Release{}, fmt.Errorf(text.ErrUpdateNoTag)
	}
	return r, nil
}

// Check reports the latest release when it is newer than this build. An
// unreachable or unreadable API is not an error the user should see: the
// caller is told there is no update and the reason goes to the log.
func Check(ctx context.Context) (Release, bool) {
	return checkFrom(ctx, text.UpdateAPILatest)
}

func checkFrom(ctx context.Context, url string) (Release, bool) {
	log.Print(text.LogUpdateChecking)
	r, err := latestFrom(ctx, url)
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
