// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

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

type Release struct {
	Tag   string
	Notes string
	URL   string
}

type ref struct {
	Ref    string `json:"ref"`
	Object struct {
		SHA  string `json:"sha"`
		Type string `json:"type"`
	} `json:"object"`
}

type tagObject struct {
	Tag     string `json:"tag"`
	Message string `json:"message"`
}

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
