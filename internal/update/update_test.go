// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package update

import (
	"context"
	"net/http"
	"net/http/httptest"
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

func TestLatestReadsTheTagAndURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ua := r.Header.Get("User-Agent"); ua == "" {
			t.Error("the request carried no User-Agent, which GitHub rejects")
		}
		_, _ = w.Write([]byte(`{"tag_name":"v2.3.4","name":"DXClash v2.3.4",` +
			`"body":"notes","html_url":"https://example.invalid/releases/v2.3.4"}`))
	}))
	defer srv.Close()

	r, err := latestFrom(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if r.Tag != "v2.3.4" {
		t.Errorf("Tag = %q, want v2.3.4", r.Tag)
	}
	if r.URL != "https://example.invalid/releases/v2.3.4" {
		t.Errorf("URL = %q, want the release page", r.URL)
	}
}

func TestLatestRejectsABadStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	if _, err := latestFrom(context.Background(), srv.URL); err == nil {
		t.Error("a 404 from the release API should be an error")
	}
}

func TestLatestRejectsAReleaseWithoutATag(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"name":"no tag here"}`))
	}))
	defer srv.Close()

	if _, err := latestFrom(context.Background(), srv.URL); err == nil {
		t.Error("a release with no tag should be an error")
	}
}

func TestCheckStaysQuietWhenGitHubIsUnreachable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	srv.Close()

	if _, ok := checkFrom(context.Background(), srv.URL); ok {
		t.Error("an unreachable API must not report an update")
	}
}
