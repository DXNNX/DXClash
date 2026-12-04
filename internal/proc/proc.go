// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package proc

import (
	"bytes"
	"context"
	"os/exec"
	"time"
)

type Result struct {
	ReturnCode int
	Stdout     []byte
	Stderr     []byte
}

func Command(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	hide(cmd)
	return cmd
}

func Run(timeout time.Duration, stdin []byte, name string, args ...string) (*Result, error) {
	ctx := context.Background()
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	cmd := Command(ctx, name, args...)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	err := cmd.Run()
	res := &Result{Stdout: out.Bytes(), Stderr: errb.Bytes()}
	if ctx.Err() == context.DeadlineExceeded {
		res.ReturnCode = -1
		return res, ctx.Err()
	}
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			res.ReturnCode = ee.ExitCode()
			return res, nil
		}
		return nil, err
	}
	return res, nil
}
