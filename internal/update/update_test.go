// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewerComparesVersionsByNumber(t *testing.T) {
	cases := []struct {
		have, want string
		newer      bool
		why        string
	}{
		{"1.0.0", "1.0.1", true, "a later patch is an update"},
		{"1.0.0", "1.1.0", true, "a later minor is an update"},
		{"1.0.0", "2.0.0", true, "a later major is an update"},
		{"1.0.0", "1.0.0", false, "the same version is not an update"},
		{"1.0.1", "1.0.0", false, "an older release is not an update"},
		{"1.2.0", "1.10.0", true, "minor numbers compare as numbers, not as text"},
		{"1.9.0", "1.10.0", true, "9 is older than 10"},
		{"v1.0.0", "v1.0.1", true, "a leading v is ignored"},
		{"1.0.0", "v1.0.1", true, "only one side needs the v"},
		{"1.0", "1.0.1", true, "a missing patch counts as zero"},
		{"1.0.0", "1.1", true, "a short tag still compares"},
		{"1.0.0", "1.0.1-rc1", true, "a suffix after the numbers is ignored"},
		{"1.0.0", "not-a-version", false, "an unparsable tag never asks for an upgrade"},
		{"1.0.0", "", false, "an empty tag never asks for an upgrade"},
		{"1.0.0", "1.0.0.1", false, "too many parts is not a version"},
		{"1.0.0", "1.-1.0", false, "a negative part is not a version"},
		{"broken", "2.0.0", false, "an unreadable local version never asks for an upgrade"},
	}
	for _, c := range cases {
		if got := Newer(c.have, c.want); got != c.newer {
			t.Errorf("Newer(%q, %q) = %v, want %v: %s", c.have, c.want, got, c.newer, c.why)
		}
	}
}

// tagServer answers the two calls Latest makes: the tag listing, and the tag
// object that carries the annotation.
func tagServer(t *testing.T, refs, annotation string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("the request carried no User-Agent, which GitHub rejects")
		}
		switch {
		case strings.Contains(r.URL.Path, "/git/matching-refs/tags/"):
			_, _ = w.Write([]byte(refs))
		case strings.Contains(r.URL.Path, "/git/tags/"):
			if annotation == "" {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = w.Write([]byte(annotation))
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
		}
	}))
}

const oneAnnotatedTag = `[{"ref":"refs/tags/v1.0.0","object":{"sha":"abc","type":"tag"}}]`

func TestLatestReadsTheTagAndItsNotes(t *testing.T) {
	srv := tagServer(t, oneAnnotatedTag,
		`{"tag":"v1.0.0","message":"DXClash v1.0.0\n\nFirst stable release.\n"}`)
	defer srv.Close()

	r, err := latestFrom(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if r.Tag != "v1.0.0" {
		t.Errorf("Tag = %q, want v1.0.0", r.Tag)
	}
	if !strings.Contains(r.Notes, "First stable release.") {
		t.Errorf("Notes = %q, want the tag annotation", r.Notes)
	}
	if !strings.HasSuffix(r.URL, "/releases/tag/v1.0.0") {
		t.Errorf("URL = %q, want the page for this tag", r.URL)
	}
}

func TestLatestPicksTheHighestVersionNotTheLastListed(t *testing.T) {
	refs := `[{"ref":"refs/tags/v1.0.0","object":{"sha":"a","type":"tag"}},
	          {"ref":"refs/tags/v1.10.0","object":{"sha":"b","type":"tag"}},
	          {"ref":"refs/tags/v1.2.0","object":{"sha":"c","type":"tag"}}]`
	srv := tagServer(t, refs, `{"tag":"v1.10.0","message":"notes"}`)
	defer srv.Close()

	r, err := latestFrom(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if r.Tag != "v1.10.0" {
		t.Errorf("Tag = %q, want v1.10.0: 1.10 is above 1.2 and 1.0", r.Tag)
	}
}

func TestLatestIgnoresTagsThatAreNotVersions(t *testing.T) {
	refs := `[{"ref":"refs/tags/nightly","object":{"sha":"a","type":"tag"}},
	          {"ref":"refs/tags/v0.9.0","object":{"sha":"b","type":"tag"}}]`
	srv := tagServer(t, refs, `{"tag":"v0.9.0","message":"notes"}`)
	defer srv.Close()

	r, err := latestFrom(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if r.Tag != "v0.9.0" {
		t.Errorf("Tag = %q, want the only real version tag", r.Tag)
	}
}

func TestLatestAcceptsALightweightTagWithoutNotes(t *testing.T) {
	refs := `[{"ref":"refs/tags/v2.0.0","object":{"sha":"a","type":"commit"}}]`
	srv := tagServer(t, refs, "")
	defer srv.Close()

	r, err := latestFrom(context.Background(), srv.URL)
	if err != nil {
		t.Fatal("a tag with no annotation is not an error: " + err.Error())
	}
	if r.Tag != "v2.0.0" || r.Notes != "" {
		t.Errorf("got %+v, want the tag with empty notes", r)
	}
}

func TestLatestStillReportsTheTagWhenTheNotesCannotBeRead(t *testing.T) {
	srv := tagServer(t, oneAnnotatedTag, "")
	defer srv.Close()

	r, err := latestFrom(context.Background(), srv.URL)
	if err != nil {
		t.Fatal("an unreadable annotation must not lose the tag: " + err.Error())
	}
	if r.Tag != "v1.0.0" {
		t.Errorf("Tag = %q, want v1.0.0", r.Tag)
	}
}

func TestLatestRejectsARepositoryWithNoVersionTags(t *testing.T) {
	srv := tagServer(t, `[]`, "")
	defer srv.Close()

	if _, err := latestFrom(context.Background(), srv.URL); err == nil {
		t.Error("no version tags should be an error")
	}
}

func TestLatestRejectsABadStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	if _, err := latestFrom(context.Background(), srv.URL); err == nil {
		t.Error("a 404 from the API should be an error")
	}
}

func TestCheckStaysQuietWhenGitHubIsUnreachable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	srv.Close()

	if _, ok := checkFrom(context.Background(), srv.URL); ok {
		t.Error("an unreachable API must not report an update")
	}
}
