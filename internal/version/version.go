// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

// Package version records which build of DXClash this is.
package version

// Current is the version of this build. build.ps1 overrides it at link time
// from the git tag, so a release binary reports the tag it was cut from and a
// local build reports the constant below.
var Current = "1.0.0"
