// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

//go:build !windows

package proc

import "os/exec"

func hide(cmd *exec.Cmd) {}
